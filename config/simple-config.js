// Simple, reliable configuration for Privycs Frontend
// NO async loading, NO complex logic, DIRECT configuration

window.PRIVYCS_CONFIG = {
  loading: false,
  system_config: {
    hostname: 'privycs-dev',
    domain: 'privycs.com',
    production_domain: 'privycs.com',
    subdomains: {
      app: 'app',
      gateway: 'gateway'
    }
  },
  gateway: {
    host: '0.0.0.0',
    port: 8090,
    websocket_enabled: true,
    tls_enabled: true
  },
  frontend: {
    port: 3000,
    host: '0.0.0.0',
    api_base_url: 'https://gateway.privycs.com',
    latency_api_url: 'https://gateway.privycs.com/api/v1/latency',
    websocket_url: 'wss://gateway.privycs.com/ws'
  },
  environment: 'production'
};

// Immediately dispatch config loaded event
window.dispatchEvent(new CustomEvent('privycs-config-loaded', { 
  detail: window.PRIVYCS_CONFIG 
}));

console.log('Simple Privycs configuration loaded successfully');