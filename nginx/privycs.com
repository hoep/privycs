# privycs.com SSL Termination and Reverse Proxy Configuration
# HTTP to HTTPS redirect
server {
    listen 80;
    listen [::]:80;
    server_name privycs.com app.privycs.com gateway.privycs.com *.privycs.com;

    # Always redirect HTTP to HTTPS
    return 301 https://$server_name$request_uri;
}

# HTTPS SSL termination and reverse proxy
# Main Application (app.privycs.com)
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name app.privycs.com;

    # SSL Certificate Configuration
    ssl_certificate /etc/letsencrypt/live/privycs.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/privycs.com/privkey.pem;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    # Frontend Static Files (Vue.js application)
    # deploy-frontend.sh publishes the built bundle here; install.sh uses the
    # same path. Serving straight out of a source checkout works only on a
    # developer machine.
    location / {
        root /var/www/html;
        try_files $uri $uri/ /index.html;

        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }

    # API Reverse Proxy to Gateway
    location /api/ {
        proxy_pass http://localhost:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_buffering off;
    }

    # WebSocket support for real-time features
    location /ws/ {
        proxy_pass http://localhost:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
        proxy_connect_timeout 86400;
    }
}

# Gateway API (gateway.privycs.com)
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name gateway.privycs.com;

    # SSL Certificate Configuration
    ssl_certificate /etc/letsencrypt/live/privycs.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/privycs.com/privkey.pem;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers for API
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-Frame-Options DENY always;

    # CORS Headers for API access
    add_header Access-Control-Allow-Origin https://app.privycs.com always;
    add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
    add_header Access-Control-Allow-Headers "Authorization, Content-Type, Accept" always;
    add_header Access-Control-Allow-Credentials true always;

    # Handle preflight requests
    location ~ ^/api/ {
        if ($request_method = 'OPTIONS') {
            add_header Access-Control-Allow-Origin https://app.privycs.com;
            add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, Accept";
            add_header Access-Control-Allow-Credentials true;
            add_header Content-Length 0;
            add_header Content-Type text/plain;
            return 204;
        }

        # Direct API proxy to Gateway
        proxy_pass http://localhost:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_buffering off;
    }

    # WebSocket support for Gateway API
    location /ws/ {
        proxy_pass http://localhost:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
        proxy_connect_timeout 86400;
    }

    # Root redirects to API documentation
    location = / {
        return 301 https://gateway.privycs.com/docs;
    }

    # API Documentation
    location /docs {
        return 200 '{"message": "Privycs Gateway API", "version": "v1", "endpoints": "/api/v1/*", "domain": "privycs.com"}';
        add_header Content-Type application/json;
    }
}

# Main Domain (privycs.com) - redirects to app
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name privycs.com;

    # SSL Certificate Configuration
    ssl_certificate /etc/letsencrypt/live/privycs.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/privycs.com/privkey.pem;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Redirect to app subdomain
    return 301 https://app.privycs.com$request_uri;
}

# Fallback for other subdomains
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name *.privycs.com;

    # SSL Certificate Configuration
    ssl_certificate /etc/letsencrypt/live/privycs.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/privycs.com/privkey.pem;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Catch-all for undefined subdomains
    location / {
        return 200 '{"error": "Subdomain not configured", "available": ["app.privycs.com", "gateway.privycs.com"], "domain": "privycs.com"}';
        add_header Content-Type application/json;
    }
}
