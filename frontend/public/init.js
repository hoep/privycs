// Remove loading screen when app is ready
window.addEventListener('load', function() {
  setTimeout(function() {
    var loading = document.getElementById('app-loading');
    if (loading) {
      loading.style.opacity = '0';
      loading.style.transition = 'opacity 0.3s ease';
      setTimeout(function() { loading.remove(); }, 300);
    }
    document.documentElement.style.visibility = 'visible';
  }, 500);
});

// Initialize theme from localStorage or system preference
// MUST use 'privycs-ui-mode' to match uiTheme.js store
(function initTheme() {
  try {
    var savedMode = localStorage.getItem('privycs-ui-mode');
    if (savedMode) {
      if (savedMode === 'dark') {
        document.documentElement.classList.add('dark');
      } else if (savedMode === 'system') {
        if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
          document.documentElement.classList.add('dark');
        }
      }
    } else {
      document.documentElement.classList.add('dark');
    }
  } catch (error) {
    document.documentElement.classList.add('dark');
  }
})();
