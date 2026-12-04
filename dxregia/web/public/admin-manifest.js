// Nel pannello di amministrazione l'app installabile è un'altra: si apre direttamente in /admin, con la sua icona.
// Sta in un file a parte perché la politica di sicurezza (script-src 'self') blocca gli script inline.
if (location.pathname === '/admin' || location.pathname.indexOf('/admin/') === 0) {
  document.querySelector('link[rel=manifest]').href = '/admin.webmanifest'
  document.querySelector('link[rel=apple-touch-icon]').href = '/admin-apple-touch-icon.png'
  document.querySelector('meta[name=apple-mobile-web-app-title]').content = 'DXRegia Admin'
  document.querySelector('meta[name=theme-color]').content = '#b8650d'
}
