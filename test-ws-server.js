const WebSocket = require('ws');

// Create WebSocket server on port 8090
const wss = new WebSocket.Server({ port: 8090, host: '0.0.0.0' });

console.log('Test WebSocket server started on ws://0.0.0.0:8090/ws/metrics');

// Sample metrics data matching SystemMetricsChecker format
const generateSampleMetrics = () => {
  return {
    type: "metrics",
    agent_id: "privycs-server",
    location: "privycs-frontend-server",
    timestamp: new Date(),
    data: {
      source: "system_metrics_checker",
      metric_category: "system_metrics",
      metric_type: "system",
      agent_id: "privycs-server", 
      location: "privycs-frontend-server",
      cpu_usage: Math.random() * 30 + 10, // 10-40%
      memory_usage: Math.random() * 20 + 30, // 30-50%
      memory_total: 8589934592, // 8GB
      disk_usage: 45.5,
      disk_total: 536870912000, // 500GB
      load_average: Math.random() * 2,
      process_count: 150,
      uptime_seconds: 86400,
      connected_agents: 1, // Realistic: only 1 server/agent is actually running
      network_bytes_received: 18335038987 + Math.floor(Math.random() * 1000000),
      network_bytes_sent: 21430653235 + Math.floor(Math.random() * 1000000),
      network_packets_recv: 125342156,
      network_packets_sent: 98234567,
      external_latency: [
        { name: "Microsoft Azure", host: "azure.microsoft.com", icon: "microsoft", latency: Math.random() * 30 + 10 },
        { name: "Google Cloud", host: "cloud.google.com", icon: "google", latency: Math.random() * 25 + 8 },
        { name: "Cloudflare", host: "1.1.1.1", icon: "cloudflare", latency: Math.random() * 20 + 5 }
      ],
      timestamp: new Date()
    }
  };
};

wss.on('connection', function connection(ws, req) {
  console.log('Frontend client connected from:', req.socket.remoteAddress);
  
  // Send initial metrics
  ws.send(JSON.stringify(generateSampleMetrics()));
  
  // Send metrics every 5 seconds
  const interval = setInterval(() => {
    if (ws.readyState === WebSocket.OPEN) {
      const metrics = generateSampleMetrics();
      console.log(`Sending metrics - CPU: ${metrics.data.cpu_usage.toFixed(1)}%, Memory: ${metrics.data.memory_usage.toFixed(1)}%, Agents: ${metrics.data.connected_agents}`);
      ws.send(JSON.stringify(metrics));
    }
  }, 5000);
  
  ws.on('close', () => {
    console.log('Frontend client disconnected');
    clearInterval(interval);
  });
  
  ws.on('error', (error) => {
    console.error('WebSocket error:', error);
    clearInterval(interval);
  });
});

wss.on('error', (error) => {
  console.error('WebSocket server error:', error);
});

console.log('WebSocket server ready to send metrics to frontend clients...');