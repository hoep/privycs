// Runtime configuration loaded from backend - v4.0 FINAL CORS FIX
window.PRIVYCS_CONFIG = {
  // Configuration will be loaded dynamically from /api/v1/config endpoint
  loading: true,
  version: "4.0-FINAL-CORS-NGINX-FIX",
  system_config: {
    hostname: '',
    domain: '',
    production_domain: '',
    subdomains: {
      app: '',
      gateway: ''
    }
  },
  gateway: {
    host: '',
    port: 0,
    websocket_enabled: false,
    tls_enabled: false
  },
  frontend: {
    port: 0,
    host: '',
    api_base_url: '',
    latency_api_url: '',
    websocket_url: ''
  },
  latency_monitor: {
    port: 0,
    host: '',
    providers: {},
    monitoring: {},
    frontend_origins: []
  }
};

// Function to load gateway URL from privycs.json
async function loadGatewayUrl() {
  try {
    // First try to load configuration from privycs.json
    const response = await fetch('/config/privycs.json');
    if (response.ok) {
      const config = await response.json();
      
      // Use configuration values
      const domain = config.system_config?.domain || 'localhost';
      const gatewaySubdomain = config.system_config?.subdomains?.gateway || 'gateway';
      const tlsEnabled = config.gateway?.tls_enabled !== false; // Default to true
      
      const protocol = tlsEnabled ? 'https' : 'http';
      
      // Build gateway URL from configuration
      if (domain !== 'localhost' && domain !== '127.0.0.1') {
        // Production: Use same domain with nginx routing
        return `${protocol}://app.${domain}`;
      } else {
        // Local development - use port
        const port = config.gateway?.port || 8090;
        return `${protocol}://${domain}:${port}`;
      }
    }
  } catch (error) {
    console.warn('Could not load privycs.json:', error);
  }
  
  // Fallback logic if privycs.json fails
  const hostname = window.location.hostname;
  
  // Production domains - use same app domain for API
  if (hostname.startsWith('app.')) {
    return `https://${hostname}`;
  }
  
  // Development/localhost - map to localhost with port
  if (hostname === 'localhost' || hostname.startsWith('10.') || hostname.startsWith('192.') || hostname.startsWith('127.')) {
    return `https://${hostname}:8090`;
  }
  
  // Fallback - ALWAYS use nginx routing for privycs domains (including privycs-dev)
  if (hostname.includes('privycs')) {
    console.log('🔧 Runtime config: Using nginx routing for', hostname);
    return `https://${hostname}`;
  }
  // Other domains - use nginx routing (no port)
  console.log('🔧 Runtime config: Using nginx routing for other domain', hostname);
  return `https://${hostname}`;
}

// Function to load configuration from backend
async function loadPrivycsConfig() {
  try {
    const gatewayUrl = await loadGatewayUrl();
    const response = await fetch(`${gatewayUrl}/api/v1/config`);
    
    if (response.ok) {
      const config = await response.json();
      window.PRIVYCS_CONFIG = { ...config, loading: false };
      
      // Dispatch custom event to notify components that config is loaded
      window.dispatchEvent(new CustomEvent('privycs-config-loaded', { 
        detail: window.PRIVYCS_CONFIG 
      }));
    } else {
      console.warn('Failed to load Privycs configuration from:', gatewayUrl);
      // Fallback configuration based on current domain
      setFallbackConfig(gatewayUrl);
    }
  } catch (error) {
    console.warn('Error loading Privycs configuration:', error);
    // Fallback configuration based on current domain
    const gatewayUrl = await loadGatewayUrl();
    setFallbackConfig(gatewayUrl);
  }
}

// Set fallback configuration when API is not available
function setFallbackConfig(gatewayUrl) {
  const hostname = window.location.hostname;
  
  window.PRIVYCS_CONFIG = {
    loading: false,
    system_config: {
      hostname: hostname,
      domain: hostname.includes('.') ? hostname.split('.').slice(-2).join('.') : 'localhost',
      production_domain: hostname.includes('.') ? hostname.split('.').slice(-2).join('.') : 'localhost',
      subdomains: {
        app: 'app',
        gateway: 'gateway'
      }
    },
    gateway: {
      host: hostname,
      port: 8090,
      websocket_enabled: true,
      tls_enabled: true
    },
    frontend: {
      port: 3000,
      host: hostname,
      api_base_url: `https://${hostname}`,
      latency_api_url: `https://${hostname}`,
      websocket_url: `wss://${hostname}`
    }
  };
  
  // Dispatch event with fallback config
  window.dispatchEvent(new CustomEvent('privycs-config-loaded', { 
    detail: window.PRIVYCS_CONFIG 
  }));
  
  console.log('Using fallback configuration for:', hostname);
}

// Auto-load configuration when script loads
loadPrivycsConfig();