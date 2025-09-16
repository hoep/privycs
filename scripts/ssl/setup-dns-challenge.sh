#!/bin/bash

# Privycs DNS Challenge Setup Script
# Sets up Let's Encrypt wildcard certificates using DNS challenge
# Supports multiple DNS providers: Cloudflare, Route53, DigitalOcean

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
CONFIG_DIR="$SCRIPT_DIR/config"
SSL_DIR="$PROJECT_ROOT/ssl"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
DOMAIN="${PRIVYCS_DOMAIN:-privycs.com}"
EMAIL="${PRIVYCS_EMAIL:-admin@privycs.com}"
DNS_PROVIDER="${DNS_PROVIDER:-cloudflare}"

echo -e "${BLUE}🔒 Privycs DNS Challenge Setup${NC}"
echo -e "${BLUE}================================${NC}"
echo "Domain: $DOMAIN"
echo "Email: $EMAIL" 
echo "DNS Provider: $DNS_PROVIDER"
echo ""

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   echo -e "${RED}❌ This script should NOT be run as root${NC}"
   echo "Run as normal user - sudo will be called when needed"
   exit 1
fi

# Ensure required directories exist
mkdir -p "$CONFIG_DIR" "$SSL_DIR"

# Function to install certbot
install_certbot() {
    echo -e "${YELLOW}📦 Installing certbot...${NC}"
    
    if command -v certbot &> /dev/null; then
        echo -e "${GREEN}✅ certbot already installed${NC}"
        return 0
    fi
    
    # Detect OS and install certbot
    if [[ -f /etc/debian_version ]]; then
        sudo apt-get update
        sudo apt-get install -y certbot
    elif [[ -f /etc/redhat-release ]]; then
        sudo yum install -y certbot || sudo dnf install -y certbot
    else
        echo -e "${RED}❌ Unsupported OS. Please install certbot manually${NC}"
        exit 1
    fi
}

# Function to install DNS plugin
install_dns_plugin() {
    echo -e "${YELLOW}📦 Installing DNS plugin for $DNS_PROVIDER...${NC}"
    
    case "$DNS_PROVIDER" in
        cloudflare)
            if [[ -f /etc/debian_version ]]; then
                sudo apt-get install -y python3-certbot-dns-cloudflare
            elif [[ -f /etc/redhat-release ]]; then
                sudo yum install -y python3-certbot-dns-cloudflare || sudo dnf install -y python3-certbot-dns-cloudflare
            fi
            ;;
        route53)
            if [[ -f /etc/debian_version ]]; then
                sudo apt-get install -y python3-certbot-dns-route53
            elif [[ -f /etc/redhat-release ]]; then
                sudo yum install -y python3-certbot-dns-route53 || sudo dnf install -y python3-certbot-dns-route53
            fi
            ;;
        digitalocean)
            if [[ -f /etc/debian_version ]]; then
                sudo apt-get install -y python3-certbot-dns-digitalocean
            elif [[ -f /etc/redhat-release ]]; then
                sudo yum install -y python3-certbot-dns-digitalocean || sudo dnf install -y python3-certbot-dns-digitalocean
            fi
            ;;
        *)
            echo -e "${RED}❌ Unsupported DNS provider: $DNS_PROVIDER${NC}"
            echo "Supported providers: cloudflare, route53, digitalocean"
            exit 1
            ;;
    esac
}

# Function to create DNS credentials file
create_dns_credentials() {
    echo -e "${YELLOW}🔑 Setting up DNS credentials...${NC}"
    
    case "$DNS_PROVIDER" in
        cloudflare)
            local creds_file="$CONFIG_DIR/cloudflare.ini"
            if [[ ! -f "$creds_file" ]]; then
                cat > "$creds_file" << EOF
# Cloudflare API credentials for DNS challenge
# Get your API token from: https://dash.cloudflare.com/profile/api-tokens
# Required permissions: Zone:Read, DNS:Edit for all zones

dns_cloudflare_api_token = YOUR_CLOUDFLARE_API_TOKEN_HERE
EOF
                chmod 600 "$creds_file"
                echo -e "${YELLOW}⚠️  Created template: $creds_file${NC}"
                echo -e "${YELLOW}⚠️  Please edit this file and add your Cloudflare API token${NC}"
                echo ""
                echo "1. Go to: https://dash.cloudflare.com/profile/api-tokens"
                echo "2. Create token with permissions: Zone:Read, DNS:Edit"
                echo "3. Edit: $creds_file"
                echo "4. Replace YOUR_CLOUDFLARE_API_TOKEN_HERE with your token"
                echo ""
                echo -e "${RED}❌ Setup incomplete - credentials file needs configuration${NC}"
                return 1
            else
                echo -e "${GREEN}✅ Cloudflare credentials file exists${NC}"
                return 0
            fi
            ;;
        route53)
            echo -e "${YELLOW}⚠️  For Route53, ensure AWS credentials are configured:${NC}"
            echo "1. AWS CLI: aws configure"
            echo "2. Environment variables: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY"
            echo "3. IAM role with Route53 permissions"
            ;;
        digitalocean)
            local creds_file="$CONFIG_DIR/digitalocean.ini"
            if [[ ! -f "$creds_file" ]]; then
                cat > "$creds_file" << EOF
# DigitalOcean API credentials for DNS challenge
# Get your API token from: https://cloud.digitalocean.com/account/api/tokens

dns_digitalocean_token = YOUR_DIGITALOCEAN_API_TOKEN_HERE
EOF
                chmod 600 "$creds_file"
                echo -e "${YELLOW}⚠️  Created template: $creds_file${NC}"
                echo -e "${YELLOW}⚠️  Please edit this file and add your DigitalOcean API token${NC}"
                return 1
            else
                echo -e "${GREEN}✅ DigitalOcean credentials file exists${NC}"
                return 0
            fi
            ;;
    esac
}

# Function to test DNS credentials
test_dns_credentials() {
    echo -e "${YELLOW}🧪 Testing DNS credentials...${NC}"
    
    case "$DNS_PROVIDER" in
        cloudflare)
            local creds_file="$CONFIG_DIR/cloudflare.ini"
            if grep -q "YOUR_CLOUDFLARE_API_TOKEN_HERE" "$creds_file" 2>/dev/null; then
                echo -e "${RED}❌ Please configure your Cloudflare API token${NC}"
                return 1
            fi
            ;;
        digitalocean)
            local creds_file="$CONFIG_DIR/digitalocean.ini"
            if grep -q "YOUR_DIGITALOCEAN_API_TOKEN_HERE" "$creds_file" 2>/dev/null; then
                echo -e "${RED}❌ Please configure your DigitalOcean API token${NC}"
                return 1
            fi
            ;;
    esac
    
    echo -e "${GREEN}✅ DNS credentials appear to be configured${NC}"
    return 0
}

# Function to generate certificate
generate_certificate() {
    echo -e "${YELLOW}🔒 Generating wildcard certificate...${NC}"
    
    local certbot_cmd="sudo certbot certonly"
    local dns_plugin_args=""
    
    case "$DNS_PROVIDER" in
        cloudflare)
            dns_plugin_args="--dns-cloudflare --dns-cloudflare-credentials $CONFIG_DIR/cloudflare.ini"
            ;;
        route53)
            dns_plugin_args="--dns-route53"
            ;;
        digitalocean)
            dns_plugin_args="--dns-digitalocean --dns-digitalocean-credentials $CONFIG_DIR/digitalocean.ini"
            ;;
    esac
    
    # Execute certbot command
    $certbot_cmd \
        $dns_plugin_args \
        --non-interactive \
        --agree-tos \
        --email "$EMAIL" \
        -d "*.$DOMAIN" \
        -d "$DOMAIN" \
        --keep-until-expiring
        
    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✅ Certificate generated successfully${NC}"
        return 0
    else
        echo -e "${RED}❌ Certificate generation failed${NC}"
        return 1
    fi
}

# Function to deploy certificate
deploy_certificate() {
    echo -e "${YELLOW}📋 Deploying certificate to Privycs...${NC}"
    
    local cert_dir="/etc/letsencrypt/live/$DOMAIN"
    
    if [[ ! -d "$cert_dir" ]]; then
        echo -e "${RED}❌ Certificate directory not found: $cert_dir${NC}"
        return 1
    fi
    
    # Copy certificates to SSL directory
    sudo cp "$cert_dir/fullchain.pem" "$SSL_DIR/privycs.crt"
    sudo cp "$cert_dir/privkey.pem" "$SSL_DIR/privycs.key"
    sudo cp "$cert_dir/chain.pem" "$SSL_DIR/privycs-chain.crt" 2>/dev/null || true
    
    # Set appropriate permissions
    sudo chown $(whoami):$(whoami) "$SSL_DIR/privycs.crt" "$SSL_DIR/privycs.key"
    sudo chmod 644 "$SSL_DIR/privycs.crt"
    sudo chmod 600 "$SSL_DIR/privycs.key"
    
    echo -e "${GREEN}✅ Certificate deployed to: $SSL_DIR/${NC}"
    
    # Show certificate info
    echo ""
    echo -e "${BLUE}📋 Certificate Information:${NC}"
    openssl x509 -in "$SSL_DIR/privycs.crt" -text -noout | grep -E "(Subject:|DNS:|Not Before|Not After)"
    
    return 0
}

# Main execution
main() {
    install_certbot
    install_dns_plugin
    
    if ! create_dns_credentials; then
        echo ""
        echo -e "${YELLOW}⏸️  Setup paused - please configure credentials${NC}"
        echo "After configuring credentials, run this script again to continue"
        exit 1
    fi
    
    if ! test_dns_credentials; then
        echo ""
        echo -e "${RED}❌ DNS credentials test failed${NC}"
        exit 1
    fi
    
    generate_certificate
    deploy_certificate
    
    echo ""
    echo -e "${GREEN}🎉 DNS Challenge setup completed successfully!${NC}"
    echo ""
    echo -e "${BLUE}Next steps:${NC}"
    echo "1. Run: ./scripts/ssl/renew-certificates.sh (test renewal)"
    echo "2. Setup auto-renewal: sudo systemctl enable privycs-cert-renewal.timer"
    echo "3. Configure Gateway to use new certificates"
    echo ""
    echo -e "${BLUE}Certificate files:${NC}"
    echo "  Certificate: $SSL_DIR/privycs.crt"
    echo "  Private Key: $SSL_DIR/privycs.key"
    echo ""
}

# Run main function
main "$@"