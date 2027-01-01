package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// noDirectoryListing non mostra l'elenco dei file di una cartella (per esempio /assets/): serve solo i file veri.
func noDirectoryListing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") && r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// uncachedErrors toglie la cache a ogni risposta d'errore: la cache lunga dei file in /assets non deve far restare per un anno un 404.
type uncachedErrors struct{ http.ResponseWriter }

func (w uncachedErrors) WriteHeader(code int) {
	if code >= 400 {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.ResponseWriter.WriteHeader(code)
}

// Unwrap lascia a http.ResponseController l'accesso al writer vero.
func (w uncachedErrors) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// staticFiles serve il sito compilato. I file in /assets hanno il codice nel nome e non cambiano mai; il resto va ricontrollato
// ad ogni apertura.
func staticFiles(dir string) http.HandlerFunc {
	files := noDirectoryListing(http.FileServer(http.Dir(dir)))
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(uncachedErrors{w}, r)
	}
}

type listenerStatus struct {
	Address   string    `json:"address"`
	State     string    `json:"state"`
	CheckedAt time.Time `json:"checkedAt"`
}

func checkListener(ctx context.Context, address string) listenerStatus {
	status := listenerStatus{Address: address, State: "unreachable"}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err == nil {
		defer conn.Close()
		if conn.SetReadDeadline(deadline) == nil {
			status.State = "unexpected"
			scanner := bufio.NewScanner(io.LimitReader(conn, 65536))
			scanner.Split(func(data []byte, _ bool) (int, []byte, error) {
				if bytes.Contains(data, []byte("login: ")) {
					return len(data), data, nil
				}
				return 0, nil, nil
			})
			if scanner.Scan() {
				status.State = "ready"
			}
		}
	}
	status.CheckedAt = time.Now().UTC()
	return status
}

func main() {
	port := flag.Int("port", 8080, "HTTP port")
	httpBind := flag.String("http-bind", "127.0.0.1", "HTTP bind address")
	target := flag.String("telnet", "127.0.0.1:7300", "DXSpider host:port")
	web := flag.String("web", "../web/dist", "built Svelte directory")
	bootstrapFile := flag.String("bootstrap-password-file", "", "private file for the temporary sysop password")
	setupRoot := flag.String("setup-root", "", "fresh Mojo checkout for local setup")
	setupPerl := flag.String("setup-perl", "", "Perl executable for starting Mojo during setup")
	setupFixedPort := flag.Bool("setup-fixed-telnet-port", false, "require the Telnet port published by the container")
	setupInternal := flag.Int("setup-internal-port", 27754, "Mojo internal loopback port")
	backupTool := flag.String("backup-tool", "", "path to the installed backup utility")
	mailRelay := flag.Bool("mail-relay", false, "read a message on stdin and send it to the recipients given as arguments, using the panel SMTP settings")
	webPortFile := flag.String("web-port-file", "", "persistent HTTP port settings for native installations")
	flag.Parse()

	if *mailRelay {
		if err := relayMessage(*setupRoot, flag.Args(), os.Stdin); err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			os.Exit(1)
		}
		return
	}

	if net.ParseIP(*httpBind) == nil {
		log.Fatal("Invalid HTTP bind IP")
	}
	if *port < 1 || *port > 65535 {
		log.Fatal("HTTP port must be between 1 and 65535")
	}
	host, targetPort, err := net.SplitHostPort(*target)
	number, portErr := strconv.Atoi(targetPort)
	if err != nil || host == "" || portErr != nil || number < 1 || number > 65535 {
		log.Fatal("Telnet endpoint must be host:port")
	}
	if _, err := os.Stat(filepath.Join(*web, "index.html")); err != nil {
		log.Fatalf("Build the web frontend first: %v", err)
	}

	service, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var children sync.WaitGroup
	mux := http.NewServeMux()
	auth, err := registerAuth(mux, *setupRoot, *bootstrapFile)
	if err != nil {
		log.Fatal(err)
	}
	if err := registerPartners(service, mux, *setupRoot, auth); err != nil {
		log.Fatal(err)
	}
	registerBackupVerification(mux, auth, *backupTool)
	telegramBackups = registerBackups(service, mux, auth, *setupRoot, *backupTool)
	registerPresence(mux, *setupRoot, auth)
	registerNetworkMap(mux, *setupRoot)
	registerLocatorLookup(service, mux, *setupRoot, auth)
	registerRecords(service, mux, *setupRoot, auth)
	registerCountries(mux, *setupRoot, auth)
	registerSecurity(mux, auth)
	registerSMTP(mux, *setupRoot, auth)
	registerNodeFiles(mux, *setupRoot, auth)
	go refreshIssueCountries(service, *setupRoot)
	registerNodeLists(mux, *setupRoot, auth)
	registerConnections(mux, *setupRoot, auth)
	registerPartnerMailHistory(mux, *setupRoot, auth)
	registerEmailPreferences(mux, *setupRoot, auth)
	registerSupportRobot(mux, *setupRoot, auth)
	registerInvites(mux, *setupRoot, auth)
	if err := installMailRelay(*setupRoot); err != nil {
		log.Printf("Relay email del motore non installato: %v", err)
	}
	registerTelegram(service, mux, *setupRoot, auth)
	registerEffects(mux, *setupRoot, auth)
	registerUsers(mux, *setupRoot, auth)
	registerAutoPartner(mux, *setupRoot, auth)
	registerLive(mux, *setupRoot, auth)
	registerMojoLog(mux, auth, *setupRoot)
	registerTelnetPassword(mux, auth, *setupRoot)
	registerTelnetOptions(mux, auth, *setupRoot)
	spots := registerSpots(mux, *setupRoot, loadQSLDirectory(service, *setupRoot))
	registerBulletins(mux, *setupRoot)
	registerSolarConditions(service, mux, *setupRoot)
	registerRBN(mux, *setupRoot, auth)
	registerNodeHealth(service, mux, *setupRoot, auth, spots)
	registerADXO(service, mux, *setupRoot)
	registerEngineVersion(mux, *setupRoot)
	registerUpdate(mux, *setupRoot, auth)
	if err := registerContacts(service, mux, *setupRoot, auth); err != nil {
		log.Fatal(err)
	}
	traffic, err := registerTraffic(mux, *setupRoot, auth)
	if err != nil {
		log.Fatal(err)
	}
	registerAnalytics(mux, *setupRoot, auth, traffic)
	registerPartnerHealth(mux, *setupRoot, auth)
	registerClusterStats(mux, *setupRoot)
	var activeTarget atomic.Value
	activeTarget.Store(*target)
	if err := registerSetup(service, &children, mux, *setupRoot, *setupPerl, *setupInternal, number, *setupFixedPort, auth, func(port int) {
		activeTarget.Store(net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	}); err != nil {
		log.Fatal(err)
	}
	registerTelnetConsole(mux, auth, func() string { return activeTarget.Load().(string) })
	mux.HandleFunc("GET /api/listener", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		status := checkListener(r.Context(), activeTarget.Load().(string))
		if auth == nil || !auth.allowed(r) {
			status.Address = "" // l'indirizzo interno del motore non serve ai visitatori
		}
		if err := json.NewEncoder(w).Encode(status); err != nil {
			log.Print(err)
		}
	})
	for _, route := range []string{"GET /registrazione", "GET /registrazione/conferma"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			traffic.view(r)
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(*web, "index.html"))
		})
	}
	for _, route := range []string{"GET /collegati", "GET /contatti"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			traffic.view(r)
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(*web, "index.html"))
		})
	}
	mux.HandleFunc("GET /spots", func(w http.ResponseWriter, r *http.Request) {
		traffic.view(r)
		w.Header().Set("Cache-Control", "no-cache")
		page, err := os.ReadFile(filepath.Join(*web, "index.html"))
		if err != nil {
			http.Error(w, "Pagina non disponibile", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(publicIndex(page, *setupRoot))
	})
	mux.HandleFunc("GET /telegram", func(w http.ResponseWriter, r *http.Request) {
		traffic.view(r)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(*web, "index.html"))
	})
	mux.HandleFunc("GET /statistiche", func(w http.ResponseWriter, r *http.Request) {
		traffic.view(r)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(*web, "index.html"))
	})
	// Il pannello sysop vive su /admin e non è collegato da nessuna pagina pubblica.
	adminPage := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, filepath.Join(*web, "index.html"))
	}
	mux.HandleFunc("GET /mobile", adminPage)
	// Per /admin il manifest, l'icona e il titolo dell'app sono quelli del pannello, già nella pagina (non cambiati dopo da uno script):
	// così il telefono installa l'app Admin e non quella del cluster.
	adminApp := func(w http.ResponseWriter, r *http.Request) {
		page, err := os.ReadFile(filepath.Join(*web, "index.html"))
		if err != nil {
			http.Error(w, "Pagina non disponibile", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(adminIndex(page))
	}
	mux.HandleFunc("GET /admin", adminApp)
	mux.HandleFunc("GET /admin/", adminApp)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/spots", http.StatusFound)
	})
	mux.HandleFunc("GET /", staticFiles(*web))
	httpPort, err := loadWebPort(*webPortFile, *port)
	if err != nil {
		log.Fatalf("Load HTTP port: %v", err)
	}
	server := &http.Server{Addr: net.JoinHostPort(*httpBind, strconv.Itoa(httpPort)), Handler: secure(mux),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 120 * time.Second, MaxHeaderBytes: 32 << 10}
	webListener := &webListener{server: server, host: *httpBind, port: httpPort, path: *webPortFile}
	webListener.listener, err = webListener.bind(httpPort)
	if err != nil {
		log.Fatalf("HTTP listen: %v", err)
	}
	webListener.register(mux, auth)
	go webListener.serve(webListener.listener)
	<-service.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	children.Wait()
}
