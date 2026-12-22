package Local;
# DXREGIA-MANAGED-HOOK: file gestito da DXRegia, sostituito a ogni aggiornamento. Le modifiche locali vanno in altri file.

use strict;
use JSON ();

my $last_write = 0;
my $applied_profile = "";
my $rbn_alias = 'DX0RBN';
my $rbn_owner = 'DXRegia RBN';
my $rbn_enabled = 0;
my $rbn_next_attempt = 0;
my $rbn_error = '';
my @rbn_spots;
my %node_spot_at;
my $countries_next = 0;

sub init {
    # Remember when each neighbouring node last sent a DX spot (PC11/PC61), for the panel's "silent partners".
    my $handle_spot = \&DXProt::handle_11;
    no warnings 'redefine';
    *DXProt::handle_11 = sub {
        my ($self, $pcno, $line, $origin, $pc, $recurse) = @_;
        if (!$recurse && ref($self) && eval { $self->is_node }) {
            my $call = eval { "" . $self->call };
            $node_spot_at{$call} = time if defined $call && length($call);
        }
        goto &$handle_spot;
    };
    # Observe the curated candidates once before the engine applies each user's filters.
    my $send = \&RBN::send_dx_spot;
    no warnings 'redefine';
    *RBN::send_dx_spot = sub {
        if ($rbn_enabled && $_[0]->conn && $_[0]->conn->{outgoing}) {
            eval { capture_rbn_spot($_[1], $_[2]); 1 }
                or DXDebug::dbg("DXRegia RBN capture: $@");
        }
        goto &$send;
    };
}

sub capture_rbn_spot {
    my ($quality, $candidate) = @_;
    my $best;
    for my $spot (@$candidate) {
        next unless ref($spot) eq 'ARRAY';
        my $mode = $spot->[RBN::RMode()] // '';
        next unless $mode =~ /\A(?:CW|RTT|RTTY)\z/i;
        my $db = $spot->[RBN::RStrength()];
        next unless defined $db && $db =~ /\A-?\d{1,3}\z/;
        $best = $spot if !$best || $db > $best->[RBN::RStrength()];
    }
    return unless $best;
    my $call = uc($best->[RBN::RCall()] // '');
    my $skimmer = uc($best->[RBN::ROrigin()] // '');
    $skimmer =~ s/-#\z//;
    my $frequency = $candidate->[RBN::CData()]->[RBN::RQrg()] // '';
    my $at = $best->[RBN::RUtz()] // '';
    return unless $call =~ /\A[A-Z0-9\/-]{2,20}\z/ && $skimmer =~ /\A[A-Z0-9\/-]{2,20}\z/
        && $frequency =~ /\A\d{1,7}(?:\.\d{1,4})?\z/ && $frequency > 0 && $at =~ /\A\d{1,12}\z/;
    my ($score) = ($quality // '') =~ /\bQ:(\d{1,2})\b/;
    my @country = Prefix::cty_data($call);
    my ($dxcc, $entity) = @country[0, 5];
    my ($prefix) = ($entity // '') =~ /-([A-Z0-9]+(?:\/[A-Z0-9]+)?)\z/i;
    unshift @rbn_spots, {
        Call => $call, Skimmer => $skimmer, Frequency => 0 + $frequency, At => int($at),
        Mode => uc($best->[RBN::RMode()]) eq 'CW' ? 'CW' : 'RTTY',
        SNR => int($best->[RBN::RStrength()]), Quality => int($score || 0),
        ($dxcc && $dxcc != 666 ? (DXCC => int($dxcc)) : ()),
        ($dxcc && $dxcc != 666 && $prefix ? (DXCCPrefix => uc($prefix)) : ()),
    };
    splice @rbn_spots, 100 if @rbn_spots > 100;
}

sub process_rbn {
    my ($now) = @_;
    my $enabled = 0;
    my $inbound_hash = '';
    if (open(my $config, '<:raw', "$main::root/local/dxregia-rbn.json")) {
        my $bytes = '';
        read($config, $bytes, 1025);
        close($config);
        my $value = length($bytes) <= 1024 ? eval { JSON::decode_json($bytes) } : undef;
        $enabled = ref($value) eq 'HASH' && JSON::is_bool($value->{Enabled}) && $value->{Enabled};
        $inbound_hash = $value->{InboundHash} // '' if $enabled;
        $enabled = 0 unless $inbound_hash =~ /\A\$2a\$10\$[.\/A-Za-z0-9]{53}\z/;
    }
    my $managed = DXChannel::get($rbn_alias);
    unless ($enabled) {
        if ($rbn_enabled) {
            my $user = DXUser::get_current($rbn_alias);
            if ($user && $user->is_rbn && ($user->name // '') eq $rbn_owner) {
                if ($managed && $managed->is_rbn) { $managed->disconnect; }
                elsif (my $connection = Msg->conns($rbn_alias)) { $connection->disconnect; }
            }
        }
        $rbn_enabled = 0;
        $rbn_next_attempt = 0;
        $rbn_error = '';
        @rbn_spots = ();
        return;
    }
    $rbn_enabled = 1;
    my $connected = scalar grep {
        $_->is_rbn && $_->conn && $_->conn->{outgoing} && ($_->conn->{peerport} // 0) == 7000
    } DXChannel::get_all();
    $rbn_error = 'conflict' if !$connected && $managed && !$managed->is_rbn;
    if (!$connected && !Msg->conns($rbn_alias) && $now >= $rbn_next_attempt) {
        $rbn_next_attempt = $now + 60;
        $rbn_error = start_rbn($inbound_hash);
    }
    my $state = $connected ? 'connected' : ($rbn_error || 'connecting');
    @rbn_spots = grep { $_->{At} >= $now - 1800 } @rbn_spots;
    my $path = "$main::local_data/dxregia-rbn.json";
    open(my $snapshot, '>:raw', "$path.tmp") or die "DXRegia RBN snapshot: $!";
    print $snapshot JSON::encode_json({ At => int($now), State => $state, Spots => \@rbn_spots })
        or die "DXRegia RBN snapshot: $!";
    close($snapshot) or die "DXRegia RBN snapshot: $!";
    rename("$path.tmp", $path) or die "DXRegia RBN snapshot: $!";
}

sub start_rbn {
    my ($inbound_hash) = @_;
    return 'conflict' if $rbn_alias eq $main::mycall || $rbn_alias eq $main::myalias;
    my $user = DXUser::get_current($rbn_alias);
    if ($user) {
        return 'conflict' unless $user->is_rbn && ($user->name // '') eq $rbn_owner
            && !$user->lockout && !$user->priv;
    } else {
        $user = DXUser->new($rbn_alias) or return 'error';
        $user->sort('N');
        $user->name($rbn_owner);
        $user->homenode($main::mycall);
    }
    my $stored = '{DXREGIA-BCRYPT}' . $inbound_hash;
    if (($user->passwd // '') ne $stored) {
        # ExtMsg requires this unusable credential for inbound Telnet only.
        $user->passwd($stored);
        $user->close();
    }
    my $path = "$main::local_data/dxregia-rbn.connect";
    open(my $script, '>:raw', $path) or return 'error';
    my $written = print $script "timeout 15\nconnect telnet telnet.reversebeacon.net 7000\n'call:' '$main::mycall'\n";
    my $closed = close($script);
    my $ok = $written && $closed && eval { ExtMsg::start_connect($rbn_alias, $path); 1 };
    unlink $path;
    return $ok ? '' : 'error';
}

sub process {
    my $now = time;
    return if $now - $last_write < 5;
    $last_write = $now;
    apply_node_profile();
    apply_sysop_password();
    apply_telnet_options();
    apply_hops();
    reload_lists();
    reload_filters();
    provision_users();
    provision_partners();
    test_partner_inbound($now);
    block_partners();
    connect_partners();
    remove_partners();
    eval { process_rbn($now); 1 } or DXDebug::dbg("DXRegia RBN: $@");
    eval { export_countries($now); 1 } or DXDebug::dbg("DXRegia countries: $@");
    my @channels;
    foreach my $channel (DXChannel::get_all()) {
        next if $channel->call eq $main::mycall;
        my $connection = $channel->conn;
        next unless $connection;
        my $kind = $channel->is_node ? 'node'
                 : $channel->is_web ? 'web'
                 : $connection->isa('ExtMsg') && $channel->is_user ? 'telnet'
                 : '';
        next unless $kind;
        my ($dxcc) = $kind eq 'node' ? () : Prefix::cty_data($channel->call);
        push @channels, {
            Call => "" . $channel->call,
            Kind => $kind,
            State => "" . ($channel->state // ""),
            Since => int($channel->startt || 0),
            ($dxcc && $dxcc != 666 ? (DXCC => int($dxcc)) : ()),
            Outbound => ($kind eq 'node' && $channel->{outbound}) ? JSON::true : JSON::false,
            ($kind eq 'node' && $node_spot_at{"" . $channel->call} ? (SpotAt => int($node_spot_at{"" . $channel->call})) : ()),
        };
    }
    my $target = "$main::local_data/dxregia-presence.json";
    my $tmp = "$target.tmp";
    open(my $file, '>:raw', $tmp) or die "DXRegia snapshot: $!";
    my ($locked, $outgoing_ready, $cc_inbound_reset, $inbound_ip_ready, $partner_dxcc) = partner_account_states();
    print $file JSON::encode_json({ At => int($now), PartnerConnect => JSON::true, SysopPassword => JSON::true, Telnet => telnet_options(), Channels => \@channels, LockedPartners => $locked, OutgoingReady => $outgoing_ready, CCInboundReset => $cc_inbound_reset, InboundIPReady => $inbound_ip_ready, PartnerDXCC => $partner_dxcc }) or die "DXRegia snapshot: $!";
    close($file) or die "DXRegia snapshot: $!";
    rename($tmp, $target) or die "DXRegia snapshot: $!";
}

# Storico dei paesi: ogni minuto legge dall'archivio utenti chi si e collegato a questo nodo (campo node = nominativo
# del nodo, scritto solo al login locale) e lo somma al file precedente, cosi lo storico resta anche se il motore
# elimina i vecchi utenti. Un radioamatore conta una volta sola, anche con SSID diversi.
sub export_countries {
    my ($now) = @_;
    return if $now < $countries_next;
    $countries_next = $now + 60;
    my $dsn = $main::userdsn or return;
    require DBI;
    my $target = "$main::local_data/dxregia-countries.json";
    my %known;
    if (open(my $in, '<:raw', $target)) {
        local $/;
        my $text = <$in>;
        close($in);
        my $old = eval { JSON::decode_json($text) };
        if (ref($old) eq 'HASH' && ref($old->{Users}) eq 'ARRAY') {
            $known{$_->{Call}} = $_ for grep { ref($_) eq 'HASH' && defined $_->{Call} && length $_->{Call} } @{$old->{Users}};
        }
    }
    my $dbh = DBI->connect($dsn, $main::dbuser, $main::dbpass, { RaiseError => 1, PrintError => 0, ReadOnly => 1 }) or return;
    my $rows = eval { $dbh->selectall_arrayref('SELECT call, data FROM users WHERE data LIKE ?', undef, '%"node":"' . $main::mycall . '"%') };
    my $failure = $@;
    $dbh->disconnect;
    die $failure if $failure;
    foreach my $row (@$rows) {
        my $record = eval { JSON::decode_json($row->[1]) };
        next unless ref($record) eq 'HASH' && ($record->{sort} // 'U') eq 'U';
        (my $call = uc $row->[0]) =~ s/-[0-9]+\z//;
        next unless $call =~ /\A[A-Z0-9\/]{3,14}\z/;
        my @times = grep { defined $_ && /\A[0-9]+\z/ && $_ > 946684800 && $_ <= $now + 86400 }
            ($record->{startt}, $record->{lastin}, map { ref($_) eq 'ARRAY' ? @$_[0, 1] : () } @{ ref($record->{connlist}) eq 'ARRAY' ? $record->{connlist} : [] });
        next unless @times;
        my ($first, $last) = (sort { $a <=> $b } @times)[0, -1];
        my %years = map { $_ => 1 } map { (gmtime($_))[5] + 1900 } @times;
        my ($dxcc) = Prefix::cty_data($call);
        my $entry = $known{$call} ||= { Call => $call, First => $first, Last => $last, Years => [] };
        $entry->{First} = $first if !$entry->{First} || $first < $entry->{First};
        $entry->{Last} = $last if $last > ($entry->{Last} || 0);
        $years{$_} = 1 for @{ $entry->{Years} || [] };
        $entry->{Years} = [sort { $a <=> $b } keys %years];
        $entry->{DXCC} = int($dxcc) if $dxcc && $dxcc != 666;
    }
    my $tmp = "$target.tmp";
    open(my $file, '>:raw', $tmp) or die "DXRegia countries: $!";
    # Numeri veri nel JSON: i valori letti da testo uscirebbero tra virgolette.
    my @users = map { my $e = $known{$_}; +{ %$e, First => ($e->{First} || 0) + 0, Last => ($e->{Last} || 0) + 0, Years => [map { $_ + 0 } @{ $e->{Years} || [] }], (defined $e->{DXCC} ? (DXCC => $e->{DXCC} + 0) : ()) } } sort keys %known;
    print $file JSON::encode_json({ At => int($now), Users => \@users }) or die "DXRegia countries: $!";
    close($file) or die "DXRegia countries: $!";
    rename($tmp, $target) or die "DXRegia countries: $!";
}

sub partner_account_states {
    my (%locked, %outgoing_ready, %cc_inbound_reset, %inbound_ip_ready, %partner_dxcc);
    my @states = (\%locked, \%outgoing_ready, \%cc_inbound_reset, \%inbound_ip_ready, \%partner_dxcc);
    open(my $directory, '<:raw', "$main::root/.dxregia-partners.json") or return @states;
    my $data = do { local $/; <$directory> };
    close($directory);
    my $partners = eval { JSON::decode_json($data) };
    return @states unless ref($partners) eq 'HASH';
    for my $call (keys %$partners) {
        next unless $call =~ /\A[A-Z0-9]+(?:-[0-9]+)?\z/ && length($call) <= 12;
        next if $call eq $main::mycall || $call eq $main::myalias;
        my ($dxcc) = Prefix::cty_data($call);
        $partner_dxcc{$call} = int($dxcc) if $dxcc && $dxcc != 666;
        my $user = DXUser::get_current($call);
        $cc_inbound_reset{$call} = JSON::true if editable_ccluster_peer($user);
        $inbound_ip_ready{$call} = JSON::true if can_use_partner_inbound_ip($user);
        $outgoing_ready{$call} = JSON::true if can_connect_partner_account($user);
        next unless $user && $user->lockout;
        $locked{$call} = ($user->sort eq 'S' && ($user->priv || 0) <= 1) ? JSON::true : JSON::false;
    }
    return @states;
}

my $applied_telnet = '';

sub telnet_options {
    return {
        PasswordRequired => $main::passwdreq ? JSON::true : JSON::false,
        SlashCallsigns => $main::allowslashcall ? JSON::true : JSON::false,
        ReplaceSession => $main::bumpexisting ? JSON::true : JSON::false,
        Registration => int($main::reqreg // 0),
        ConcurrentUsers => int($main::maxconnect_user // 0),
        ConcurrentNodes => int($main::maxconnect_node // 0),
        MultipleSessions => int($main::allowmultiple // 0),
        ReconnectSeconds => int($main::min_reconnection_rate // 0),
        MaxSSID => int($main::max_ssid // 0),
    };
}

sub apply_telnet_options {
    my $path = "$main::root/local/dxregia-telnet.json";
    open(my $file, '<:raw', $path) or return;
    my $bytes = '';
    read($file, $bytes, 1025);
    close($file);
    return if !$bytes || length($bytes) > 1024 || $bytes eq $applied_telnet;
    my $value = eval { JSON::decode_json($bytes) };
    return unless ref($value) eq 'HASH';
    for my $key (qw(PasswordRequired SlashCallsigns ReplaceSession)) {
        return unless JSON::is_bool($value->{$key});
    }
    my %max = (Registration => 2, ConcurrentUsers => 1000, ConcurrentNodes => 1000,
               MultipleSessions => 15, ReconnectSeconds => 86400, MaxSSID => 15);
    foreach my $key (keys %max) {
        return unless defined $value->{$key} && $value->{$key} =~ /\A[0-9]+\z/ && $value->{$key} <= $max{$key};
    }
    $main::passwdreq = $value->{PasswordRequired} ? 1 : 0;
    $main::allowslashcall = $value->{SlashCallsigns} ? 1 : 0;
    $main::bumpexisting = $value->{ReplaceSession} ? 1 : 0;
    $main::reqreg = $value->{Registration};
    $main::maxconnect_user = $value->{ConcurrentUsers};
    $main::maxconnect_node = $value->{ConcurrentNodes};
    $main::allowmultiple = $value->{MultipleSessions};
    $main::min_reconnection_rate = $value->{ReconnectSeconds};
    $main::max_ssid = $value->{MaxSSID};
    $applied_telnet = $bytes;
}

my $applied_hops = '';

# Hop del protocollo: valore predefinito e tabella per numero PC (file scritto dal pannello).
sub apply_hops {
    my $path = "$main::root/local/dxregia-hops.json";
    open(my $file, '<:raw', $path) or return;
    my $bytes = '';
    read($file, $bytes, 4097);
    close($file);
    return if !$bytes || length($bytes) > 4096 || $bytes eq $applied_hops;
    my $value = eval { JSON::decode_json($bytes) };
    return unless ref($value) eq 'HASH';
    return unless defined $value->{Default} && $value->{Default} =~ /\A[0-9]+\z/ && $value->{Default} >= 1 && $value->{Default} <= 99;
    return unless ref($value->{Table}) eq 'HASH';
    my %table;
    foreach my $pc (keys %{$value->{Table}}) {
        my $hops = $value->{Table}{$pc};
        return unless $pc =~ /\A[0-9]{1,3}\z/ && defined $hops && $hops =~ /\A[0-9]+\z/ && $hops >= 1 && $hops <= 99;
        $table{$pc + 0} = $hops + 0;
    }
    $DXProt::def_hopcount = $value->{Default} + 0;
    %DXProt::hopcount = %table;
    $applied_hops = $bytes;
}

my %list_stamp;

# Liste di blocco: quando il pannello riscrive un file, Mojo lo rilegge senza riavvio.
sub reload_lists {
    my %jobs = (
        "$main::local_data/badword.new" => sub { BadWords::load() },
        "$main::local_data/badip.local" => sub { DXCIDR::reload() },
        "$main::local_data/baddx"       => sub { $DXProt::baddx = DXHash->new('baddx') },
        "$main::local_data/badnode.local"    => sub { $DXProt::badnode = DXHash->new('badnode') },
        "$main::local_data/badspotter.local" => sub { $DXProt::badspotter = DXHash->new('badspotter') },
    );
    foreach my $path (keys %jobs) {
        my $stamp = join(':', (stat $path)[9, 7]);
        if (!exists $list_stamp{$path}) {
            $list_stamp{$path} = $stamp;
            next;
        }
        next if $stamp eq $list_stamp{$path};
        $list_stamp{$path} = $stamp;
        eval { $jobs{$path}->(); 1 } or DXDebug::dbg("DXRegia list reload $path: $@");
    }
}

# DXRegia writes a new revision after saving the native filter. A revision
# detects multiple edits even on filesystems with one-second timestamps.
my %filter_stamp;
sub reload_filters {
    for my $sort (qw(ann route spots wcy wwv)) {
        my $path = "$main::root/filter/$sort/.dxregia-reload";
        open(my $marker, '<:raw', $path) or next;
        my $stamp = '';
        read($marker, $stamp, 64);
        close($marker);
        next if !$stamp || (exists $filter_stamp{$sort} && $filter_stamp{$sort} eq $stamp);
        $filter_stamp{$sort} = $stamp;
        for my $channel (DXChannel::get_all()) {
            next if $channel->call eq $main::mycall;
            next unless $channel->is_user || $channel->is_node;
            next if $sort eq 'route' && (!$channel->is_node || $channel->{isolate});
            Filter::load_dxchan($channel, $sort, '');
            Filter::load_dxchan($channel, $sort, 'in') if $channel->is_node;
        }
    }
}

# Utenti registrati dal portale: l'email di conferma ha già verificato l'indirizzo, qui si crea o si
# aggiorna l'account Mojo con la password scelta (solo hash bcrypt) e lo si segna come registrato.
sub provision_users {
    my $dir = "$main::local_data/dxregia-users";
    opendir(my $dh, $dir) or return;
    my @pending = grep { /\A[A-Z0-9]{3,10}[.](?:register|revoke|reset)\z/ } readdir($dh);
    closedir($dh);
    for my $file (@pending) {
        my ($call, $kind) = $file =~ /\A([A-Z0-9]+)[.](register|revoke|reset)\z/;
        my $result;
        my $channel = DXChannel::get($call);
        if ($call eq $main::mycall || $call eq $main::myalias) {
            $result = 'Indicativo riservato';
        } elsif ($kind eq 'reset') {
            # Recupero dati: cambia solo la password di un account gia registrato dal portale (hash bcrypt di DXRegia).
            my $hash = '';
            if (open(my $request, '<:raw', "$dir/$file")) {
                read($request, $hash, 61);
                close($request);
            }
            my $user = DXUser::get_current($call);
            if ($hash !~ /\A\$2a\$10\$[.\/A-Za-z0-9]{53}\z/ || !ExtMsg::supports_dxregia_bcrypt($hash)) {
                $result = 'Richiesta non valida';
            } elsif (!$user || $user->lockout || $user->priv || $user->sort ne 'U' || ($user->passwd // '') !~ /\A\{DXREGIA-BCRYPT\}/) {
                $result = 'Account non trovato';
            } else {
                $user->passwd('{DXREGIA-BCRYPT}' . $hash);
                $user->put;
                $result = 'Registrato';
            }
        } elsif ($kind eq 'revoke') {
            my $user = DXUser::get_current($call);
            if ($user && ($user->passwd // '') =~ /\A\{DXREGIA-BCRYPT\}\$2a/ && $user->sort eq 'U' && !$user->priv) {
                $user->registered(0);
                $user->passwd('');
                $user->put;
                $channel->registered(0) if $channel;
            }
            unlink "$dir/$file";
            next;
        } else {
            my $hash = '';
            if (open(my $request, '<:raw', "$dir/$file")) {
                read($request, $hash, 2049);
                close($request);
            }
            my $profile;
            if ($hash =~ /\A\{/ && length($hash) <= 2048) {
                $profile = eval { JSON::decode_json($hash) };
                $hash = '';
                if (ref($profile) eq 'HASH' &&
                    !grep { !defined($_) || ref($_) || !length($_) || length($_) > 100 ||
                            /[\p{Cc}^|{}]/ } @{$profile}{qw(Name QTH Locator)}) {
                    if ($profile->{Locator} =~ /\A[A-R]{2}[0-9]{2}(?:[A-X]{2})?\z/) {
                        $hash = $profile->{Hash} // '';
                    }
                }
            }
            if ($hash !~ /\A\$2a\$10\$[.\/A-Za-z0-9]{53}\z/ || !ExtMsg::supports_dxregia_bcrypt($hash)) {
                $result = 'Richiesta non valida';
            } else {
                my $stored = '{DXREGIA-BCRYPT}' . $hash;
                my $user = DXUser::get_current($call);
                if ($user && ($user->lockout || $user->priv || $user->sort ne 'U')) {
                    $result = 'Account Mojo esistente da verificare';
                } elsif ($user && $user->passwd && $user->passwd !~ /\A\{DXREGIA-BCRYPT\}/) {
                    $result = 'Account Mojo esistente da verificare';
                } elsif ($user && $user->passwd && $user->passwd ne $stored) {
                    $result = 'Indicativo gia registrato';
                } else {
                    my $existing = $user;
                    unless ($existing) {
                        $user = DXUser->new($call);
                        $user->sort('U');
                        $user->priv(0);
                    }
                    if ($profile) {
                        my $qra = $profile->{Locator};
                        my ($lat, $long) = DXBearing::qratoll(length($qra) == 4 ? "${qra}LL" : $qra);
                        $user->name($profile->{Name});
                        $user->qth($profile->{QTH});
                        $user->qra($qra);
                        $user->lat($lat);
                        $user->long($long);
                        $user->homenode($main::mycall);
                    }
                    $user->passwd($stored);
                    $user->registered(1);
                    $existing ? $user->put : $user->close();
                    $channel->registered(1) if $channel;
                    $result = 'Registrato';
                }
            }
        }
        my $target = "$dir/$call.result";
        open(my $ack, '>:raw', "$target.tmp") or next;
        print $ack $result or next;
        close($ack) or next;
        rename("$target.tmp", $target) or next;
        unlink "$dir/$file";
    }
}

sub apply_sysop_password {
    my $request = "$main::local_data/.dxregia-telnet-password";
    return unless open(my $pending, '<:raw', $request);
    my $hash = '';
    my $read = read($pending, $hash, 61);
    my $modified = (stat $pending)[9];
    close($pending);
    my $status = 'failed';
    if (defined($modified) && time - $modified <= 60 &&
        defined($read) && $hash =~ /\A\$2a\$10\$[.\/A-Za-z0-9]{53}\z/) {
        my $user = DXUser::get_current($main::myalias);
        if ($user && $user->priv == 9) {
            my $old = $user->passwd;
            my $saved = eval {
                die 'bcrypt unavailable' unless ExtMsg::supports_dxregia_bcrypt($hash);
                $user->passwd('{DXREGIA-BCRYPT}' . $hash);
                $user->put;
                1;
            };
            if ($saved) {
                $status = 'applied';
            } else {
                $user->passwd($old);
            }
        }
    }
    my $result = "$main::local_data/dxregia-telnet-password.result";
    if (open(my $out, '>:raw', "$result.tmp")) {
        if (print($out $status) && close($out)) {
            rename("$result.tmp", $result);
        }
    }
    unlink $request;
}

sub apply_node_profile {
    my $path = "$main::root/local/dxregia-node.json";
    open(my $file, '<:raw', $path) or return;
    my $bytes = "";
    read($file, $bytes, 8193);
    close($file);
    return if !$bytes || length($bytes) > 8192 || $bytes eq $applied_profile;
    my $config = eval { JSON::decode_json($bytes) };
    return unless ref($config) eq 'HASH' && ($config->{node} || '') eq $main::mycall &&
                  ($config->{sysop} || '') eq $main::myalias;
    my $grid = $config->{locator};
    return unless defined($grid) && $grid =~ /\A[A-R]{2}[0-9]{2}(?:[A-X]{2})?\z/;

    my ($lat, $lon) = ($config->{latitude}, $config->{longitude});
    if (!defined($lat) || !defined($lon)) {
        my @grid = split(//, $grid);
        $lon = (ord($grid[0]) - ord('A')) * 20 + $grid[2] * 2 - 180;
        $lat = (ord($grid[1]) - ord('A')) * 10 + $grid[3] - 90;
        $lon += @grid == 6 ? (ord($grid[4]) - ord('A') + .5) / 12 : 1;
        $lat += @grid == 6 ? (ord($grid[5]) - ord('A') + .5) / 24 : .5;
    }
    return unless $lat >= -90 && $lat <= 90 && $lon >= -180 && $lon <= 180;
    $main::myname = $config->{name} || $main::myalias;
    $main::myqth = $config->{qth} || $grid;
    $main::myemail = $config->{email} || '';
    ($main::mylocator, $main::mylatitude, $main::mylongitude) = ($grid, $lat, $lon);
    for my $call ($main::mycall, $main::myalias) {
        my $user = DXUser::get_current($call) or next;
        $user->name($main::myname);
        $user->qth($main::myqth);
        $user->email($main::myemail);
        $user->qra($grid);
        $user->lat($lat);
        $user->long($lon);
        $user->put;
    }
    $applied_profile = $bytes;
}

sub register_partner_account {
    my ($user, $call) = @_;
    $user->registered(1);
    $user->put;
    my $channel = DXChannel::get($call);
    $channel->registered(1) if $channel;
}

# Existing CC Cluster peers keep their type and local credentials.
sub editable_ccluster_peer {
    my ($user) = @_;
    return $user && $user->sort eq 'L' && ($user->priv || 0) <= 1 &&
        !$user->lockout;
}

sub can_connect_partner_account {
    my ($user) = @_;
    return ($user && $user->sort eq 'S' && !$user->lockout && $user->passwd) ||
        (editable_ccluster_peer($user) && $user->passwd);
}

sub can_use_partner_inbound_ip {
    my ($user) = @_;
    return editable_ccluster_peer($user) ||
        ($user && $user->sort eq 'S' && !$user->lockout && ($user->priv || 0) <= 1 && $user->passwd);
}

sub provision_partners {
    my $dir = "$main::local_data/dxregia-partners";
    opendir(my $dh, $dir) or return;
    my @pending = grep { /\A[A-Z0-9]+(?:-[0-9]+)?[.]enable\z/ } readdir($dh);
    closedir($dh);
    for my $file (@pending) {
        my ($call) = $file =~ /\A([A-Z0-9-]+)[.]enable\z/;
        my $result;
        open(my $request, '<:raw', "$dir/$file") or next;
        my $password = '';
        read($request, $password, 96);
        close($request);
        my $unlock = $password =~ s/\Aunlock-outgoing:(?=[0-9a-f]{48}\z)/outgoing-only:/;
        my $disable = $password =~ s/\Adisable-inbound:(?=[0-9a-f]{48}\z)/outgoing-only:/;
        my $outgoing = $password =~ /\Aoutgoing-only:[0-9a-f]{48}\z/;
        my $reset_cc = $password =~ s/\Areset-cc-inbound://;
        my $reset_ip = $password =~ s/\Areset-ip-inbound://;
        my $set_pw = $password =~ s/\Aset-inbound://;
        if (($reset_cc || $reset_ip || $set_pw) && $password !~ /\A\$2a\$10\$[.\/A-Za-z0-9]{53}\z/) {
            $result = 'Richiesta non valida';
        } elsif (!$reset_cc && !$reset_ip && !$set_pw && !$outgoing && $password !~ /\A[0-9a-f]{48}\z/) {
            $result = 'Richiesta non valida';
        } elsif (length($call) > 12 || $call eq $main::mycall || $call eq $main::myalias) {
            $result = 'Indicativo riservato';
        } else {
            my $user = DXUser::get_current($call);
            if ($set_pw) {
                # Imposta la password in ingresso di un nodo DXSpider normale (tipo S) scelta dal sysop; non tocca blocchi ne regole IP.
                if ($user && $user->sort eq 'S' && ($user->priv || 0) <= 1 && !$user->lockout && $user->passwd &&
                    ExtMsg::supports_dxregia_bcrypt($password)) {
                    $user->passwd('{DXREGIA-BCRYPT}' . $password);
                    register_partner_account($user, $call);
                    $result = 'Abilitato in Mojo';
                } else {
                    $result = 'Account Mojo esistente da verificare';
                }
            } elsif ($reset_cc || $reset_ip) {
                my $can_reset = $reset_ip
                    ? (-f "$dir/$call.inbound-ip" && can_use_partner_inbound_ip($user))
                    : editable_ccluster_peer($user);
                if ($can_reset && ExtMsg::supports_dxregia_bcrypt($password)) {
                    $user->passwd('{DXREGIA-BCRYPT}' . $password);
                    register_partner_account($user, $call);
                    $result = 'Abilitato in Mojo';
                } else {
                    $result = 'Account Mojo esistente da verificare';
                }
            } elsif ($unlock && (!$user || $user->sort ne 'S' || ($user->priv || 0) > 1 || !$user->lockout)) {
                $result = 'Account Mojo esistente da verificare';
            } elsif ($user && $user->sort eq 'S' && ($user->priv || 0) <= 1 && $user->lockout && !$unlock) {
                $result = 'Nodo bloccato in Mojo';
            } elsif ($disable) {
                # Chiude solo l'ingresso: la password diventa un valore che nessuno può usare,
                # l'account resta per il collegamento in uscita.
                if ($user && $user->sort eq 'S' && ($user->priv || 0) <= 1 && !$user->lockout && $user->passwd) {
                    $user->passwd('{DXREGIA-BCRYPT}' . $password);
                    $user->put;
                    $result = 'Pronto in uscita';
                } else {
                    $result = 'Account Mojo esistente da verificare';
                }
            } elsif ($outgoing && (editable_ccluster_peer($user) && $user->passwd)) {
                $result = 'Pronto in uscita';
            } elsif ($user && (($user->lockout && !$unlock) || $user->sort ne 'S' || (!$user->passwd && !$outgoing))) {
                $result = 'Account Mojo esistente da verificare';
            } else {
                if (!$user) {
                    $user = DXUser->new($call);
                    $user->registered(1);
                    $user->sort('S');
                    $user->homenode($call);
                    $user->priv(1);
                    $user->passwd($outgoing ? '{DXREGIA-BCRYPT}' . $password : $password);
                    $user->close();
                    $result = $outgoing ? 'Pronto in uscita' : 'Abilitato in Mojo';
                } else {
                    if ($outgoing) {
                        $user->lockout(0) if $unlock;
                        # Account senza password (es. creato con set/register): resta valido
                        # per il solo collegamento in uscita, senza abilitare l'accesso in ingresso.
                        $user->passwd('{DXREGIA-BCRYPT}' . $password) unless $user->passwd;
                        register_partner_account($user, $call) unless $user->registered;
                        $user->put if $unlock || $user->passwd eq ('{DXREGIA-BCRYPT}' . $password);
                        $result = $user->passwd =~ /\A\{DXREGIA-BCRYPT\}outgoing-only:/ ? 'Pronto in uscita' : 'Abilitato in Mojo';
                    } elsif ($user->passwd =~ /\A\{DXREGIA-BCRYPT\}outgoing-only:/) {
                        $user->passwd($password);
                        register_partner_account($user, $call);
                        $result = 'Abilitato in Mojo';
                    } else {
                        if ($user->passwd eq $password) {
                            register_partner_account($user, $call) unless $user->registered;
                            $result = 'Abilitato in Mojo';
                        } else {
                            $result = 'Account Mojo esistente da verificare';
                        }
                    }
                }
            }
        }
        my $target = "$dir/$call.result";
        open(my $ack, '>:raw', "$target.tmp") or next;
        print $ack $result or next;
        close($ack) or next;
        rename("$target.tmp", $target) or next;
        DXDebug::dbg("DXRegia partner $call $result") if DXDebug::isdbg('connect');
        unlink "$dir/$file";
    }
}

# Blocco di emergenza dal pannello (<NODO>.block con «1» o «0»): l'account va in lockout, quindi il nodo non può più collegarsi
# né in ingresso né in uscita, e la sessione attiva si chiude subito. Con «0» l'account torna com'era: scheda e password restano.
sub block_partners {
    my $dir = "$main::local_data/dxregia-partners";
    opendir(my $dh, $dir) or return;
    my @pending = grep { /\A[A-Z0-9]+(?:-[0-9]+)?[.]block\z/ } readdir($dh);
    closedir($dh);
    for my $file (@pending) {
        my ($call) = $file =~ /\A([A-Z0-9-]+)[.]block\z/;
        my $value = '';
        if (open(my $request, '<:raw', "$dir/$file")) {
            read($request, $value, 4);
            close($request);
        }
        next unless unlink "$dir/$file";    # ogni richiesta si esegue una sola volta
        next if length($call) > 12 || $call eq $main::mycall || $call eq $main::myalias;
        next unless $value =~ /\A[01]\z/;
        eval {
            my $user = DXUser::get_current($call);
            if ($user && ($user->priv || 0) <= 1) {    # mai un utente con privilegi
                $user->lockout($value ? 1 : 0);
                $user->put;
            }
            if ($value) {
                my $channel = DXChannel::get($call);
                $channel->disconnect if $channel;
                my $connection = Msg->conns($call);
                $connection->disconnect if $connection;
            }
            DXDebug::dbg("DXRegia partner $call " . ($value ? 'bloccato' : 'riattivato')) if DXDebug::isdbg('connect');
            1;
        } or DXDebug::dbg("DXRegia block $call: $@");
    }
}

# Un nodo eliminato dal pannello viene scollegato e il suo account Mojo viene cancellato,
# così la vecchia password non permette più di entrare.
sub remove_partners {
    my $dir = "$main::local_data/dxregia-partners";
    opendir(my $dh, $dir) or return;
    my @pending = grep { /\A[A-Z0-9]+(?:-[0-9]+)?[.]remove\z/ } readdir($dh);
    closedir($dh);
    for my $file (@pending) {
        my ($call) = $file =~ /\A([A-Z0-9-]+)[.]remove\z/;
        next unless unlink "$dir/$file";    # ogni richiesta si esegue una sola volta
        next if length($call) > 12 || $call eq $main::mycall || $call eq $main::myalias;
        eval {
            my $channel = DXChannel::get($call);
            $channel->disconnect if $channel;
            my $user = DXUser::get($call);
            $user->del if $user && $user->sort eq 'S';
        };
    }
}

sub partner_connect_script {
    my ($host, $port, $local_call, $remote_call, $password) = @_;
    my $script = "timeout 15\nconnect telnet $host $port\n'login' '$local_call'\n";
    $script .= "'password:' '$password'\n" if length($password);
    return $script . "client $remote_call telnet\n";
}

sub test_partner_inbound {
    my ($now) = @_;
    my $dir = "$main::local_data/dxregia-partners";
    opendir(my $dh, $dir) or return;
    my @tests = grep { /\A[A-Z0-9]+(?:-[0-9]+)?[.]inbound-test\z/ } readdir($dh);
    closedir($dh);
    for my $file (@tests) {
        my ($call) = split /[.]/, $file, 2;
        next if length($call) > 12 || $call eq $main::mycall || $call eq $main::myalias;
        my $path = "$dir/$file";
        open(my $request, '<:raw', $path) or next;
        my $until = '';
        read($request, $until, 32);
        close($request);
        if ($until !~ /\A[0-9]{1,12}\s*\z/ || $until <= $now) {
            unlink $path;
            next;
        }
        my $channel = DXChannel::get($call);
        $channel->disconnect if $channel && $channel->is_node && $channel->{outbound};
    }
}

sub connect_partners {
    my $dir = "$main::local_data/dxregia-partners";
    opendir(my $dh, $dir) or return;
    my @pending = grep { /\A[A-Z0-9]+(?:-[0-9]+)?[.]connect\z/ } readdir($dh);
    closedir($dh);
    foreach my $file (@pending) {
        my ($call) = $file =~ /\A([A-Z0-9-]+)[.]connect\z/;
        next if -e "$dir/$call.inbound-test";
        open(my $request, '<:raw', "$dir/$file") or next;
        my $data = '';
        read($request, $data, 1024);
        close($request);
        my ($host, $port, $password) = split(/\n/, $data, 3);
        my $user = DXUser::get($call);
        my $result = 'Account Mojo non abilitato';
        if (length($call) <= 12 && $call ne $main::mycall && $call ne $main::myalias &&
            can_connect_partner_account($user)) {
            if (DXChannel::get($call) || Msg->conns($call)) {
                $result = 'Sessione gia presente';
            } elsif (!defined($password) || $host !~ /\A[A-Za-z0-9.:-]{1,253}\z/ ||
                     $port !~ /\A[0-9]{1,5}\z/ || $port < 1 || $port > 65535 ||
                     $password !~ /\A[A-Za-z0-9]{0,72}\z/) {
                $result = 'Parametri non validi';
            } else {
                my $script = "$dir/$call.script";
                if (open(my $chat, '>:raw', $script)) {
                    chmod 0600, $script;
                    my $written = print $chat partner_connect_script($host, $port, $main::mycall, $call, $password);
                    if (close($chat) && $written) {
                        eval { ExtMsg::start_connect($call, $script); };
                        $result = $@ ? 'Avvio non riuscito' : 'Tentativo avviato';
                    }
                    unlink $script;
                }
            }
        }
        my $target = "$dir/$call.connect-result";
        open(my $ack, '>:raw', "$target.tmp") or next;
        print $ack $result or next;
        close($ack) or next;
        rename("$target.tmp", $target) or next;
        DXDebug::dbg("DXRegia partner $call $result") if DXDebug::isdbg('connect');
        unlink "$dir/$file";
    }
}

1;
