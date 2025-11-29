# Nginx Security Configuration Guide

This document provides comprehensive setup instructions for securing Nginx in both development and production environments using industry best practices.

## Overview

The Hospital Middleware System uses Nginx as a reverse proxy and HTTP server with multi-layer security configurations:

1. **Development** (`nginx.conf`) - Basic security with convenience
2. **Production** (`nginx.prod.conf`) - Full SSL/TLS with strict security headers

## Development Configuration (nginx.conf)

### Features

- ✅ Security headers (X-Frame-Options, X-Content-Type-Options, etc.)
- ✅ Gzip compression with minimum length threshold
- ✅ Hidden Nginx version (server_tokens off)
- ✅ Hidden files blocking (.well-known, .git, etc.)
- ✅ HTTP/1.1 proxy with proper headers
- ✅ WebSocket support for Vite HMR

### Security Headers Applied

| Header | Value | Purpose |
|--------|-------|---------|
| `X-Frame-Options` | SAMEORIGIN | Prevent clickjacking |
| `X-Content-Type-Options` | nosniff | Prevent MIME sniffing |
| `X-XSS-Protection` | 1; mode=block | Enable XSS filter |
| `Referrer-Policy` | strict-origin-when-cross-origin | Control referrer leakage |
| `Permissions-Policy` | geolocation=(), microphone=(), camera=() | Disable unnecessary features |

### Running Development

```bash
# Start development environment
docker-compose up --build

# View Nginx logs
docker-compose logs -f nginx
```

## Production Configuration (nginx.prod.yml)

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│ Client (HTTPS/TLS 1.2+)                                      │
└──────────────────┬──────────────────────────────────────────┘
                   │
    ┌──────────────┴──────────────┐
    │                             │
┌───v────────────┐      ┌────────v────────┐
│ HTTP (Port 80) │      │ HTTPS (Port 443) │
│ Redirect to    │      │ ssl_protocols    │
│ HTTPS 301      │      │ TLSv1.2 TLSv1.3  │
│                │      │ http2            │
└────────────────┘      └────────┬─────────┘
                                 │
                    ┌────────────┴────────────┐
                    │                         │
            ┌───────v──────┐        ┌────────v────────┐
            │ Rate Limiting│        │ Security Headers│
            │ API: 10r/s   │        │ HSTS, CSP, etc. │
            │ Auth: 5r/m   │        │                 │
            └───────┬──────┘        └────────┬────────┘
                    │                        │
            ┌───────┴────────────────────────┘
            │
    ┌───────v──────────────────┐
    │ Backend (Go)             │
    │ Frontend (React/Static)  │
    └──────────────────────────┘
```

### Features

#### 1. SSL/TLS Configuration

```nginx
# Protocols
ssl_protocols TLSv1.2 TLSv1.3;

# Strong cipher suites (ECDHE + modern algorithms)
ssl_ciphers 'ECDHE-ECDSA-AES128-GCM-SHA256:...';
ssl_prefer_server_ciphers on;

# Session optimization
ssl_session_cache shared:SSL:10m;
ssl_session_timeout 10m;
ssl_session_tickets off;

# OCSP Stapling for faster validation
ssl_stapling on;
ssl_stapling_verify on;
```

**Cipher Strength**:
- ✅ Supports TLS 1.2 (legacy support)
- ✅ Prefers TLS 1.3 (future-proof)
- ✅ ECDHE (Elliptic Curve Diffie-Hellman Ephemeral) - Perfect Forward Secrecy
- ✅ AES-GCM - Authenticated encryption
- ✅ ChaCha20-Poly1305 - Fast, secure alternative

#### 2. HTTP → HTTPS Redirect

```nginx
# HTTP server on port 80
server {
    listen 80;

    # Redirect all traffic to HTTPS
    location / {
        return 301 https://$host$request_uri;
    }

    # Allow Let's Encrypt certificate challenges
    location /.well-known/acme-challenge/ {
        root /var/www/certbot;
    }
}
```

#### 3. Security Headers (HSTS, CSP, etc.)

```nginx
# Strict Transport Security (HSTS)
# Forces browsers to use HTTPS for 1 year
add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;

# Content Security Policy (CSP)
# Restricts where resources can be loaded from
add_header Content-Security-Policy "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; ..." always;

# Other security headers
add_header X-Frame-Options "SAMEORIGIN" always;
add_header X-Content-Type-Options "nosniff" always;
add_header X-XSS-Protection "1; mode=block" always;
add_header Referrer-Policy "strict-origin-when-cross-origin" always;
add_header Permissions-Policy "geolocation=(), microphone=(), camera=()" always;
```

#### 4. Rate Limiting

```nginx
# Rate limit zones
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;      # API: 10 req/sec
limit_req_zone $binary_remote_addr zone=auth_limit:10m rate=5r/m;      # Auth: 5 req/min

# API rate limiting
location /api/ {
    limit_req zone=api_limit burst=20 nodelay;
    # ... proxy config
}

# Auth endpoint stricter limit
location ~ ^/api/v1/staff/(login|create)$ {
    limit_req zone=auth_limit burst=3 nodelay;
    # ... proxy config
}
```

#### 5. Hidden File Protection

```nginx
# Deny access to hidden files
location ~ /\. {
    deny all;
    access_log off;
    log_not_found off;
}
```

## Setup Instructions

### Prerequisites

1. **SSL Certificate** (required for production)
   - Option A: Let's Encrypt (free, automated)
   - Option B: Commercial certificate provider
   - Option C: Self-signed (development only)

2. **Domain Name**
   - Update `server_name hospital.example.com;` to your actual domain

### Step 1: Generate SSL Certificate

#### Using Let's Encrypt (Recommended)

```bash
# Install certbot
# On Ubuntu/Debian:
sudo apt-get install certbot python3-certbot-nginx

# Generate certificate
sudo certbot certonly --webroot -w /var/www/certbot -d hospital.example.com -d admin.hospital.example.com

# Certificates are saved to:
# /etc/letsencrypt/live/hospital.example.com/
```

#### Using Self-Signed Certificate (Development)

```bash
# Generate private key and certificate (valid for 365 days)
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes

# Or with all parameters automated
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes \
  -subj "/C=TH/ST=Bangkok/L=Bangkok/O=Hospital/CN=hospital.example.com"
```

### Step 2: Update Nginx Configuration

In `nginx.prod.conf`:

```nginx
server {
    listen 443 ssl http2;
    server_name hospital.example.com;  # ← Update your domain

    # Update certificate paths
    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;

    # If using full chain (recommended)
    ssl_trusted_certificate /etc/nginx/ssl/chain.pem;

    # ... rest of config
}
```

### Step 3: Mount SSL Certificates in Docker

Update `docker-compose.prod.yml`:

```yaml
services:
  nginx:
    container_name: agnos-nginx
    image: nginx:alpine
    ports:
      - "${NGINX_PORT}:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.prod.conf:/etc/nginx/nginx.conf:ro
      - /etc/letsencrypt/live/hospital.example.com:/etc/nginx/ssl:ro
      - /var/www/certbot:/var/www/certbot:ro
      - ./nginx/error_pages:/usr/share/nginx/html:ro
    depends_on:
      - backend
      - frontend
    networks:
      - agnos-network
```

### Step 4: Configure Auto-Renewal (Let's Encrypt)

```bash
# Create renewal hook to reload Nginx
sudo mkdir -p /etc/letsencrypt/renewal-hooks/post

# Create script: /etc/letsencrypt/renewal-hooks/post/nginx.sh
#!/bin/bash
docker-compose -f /path/to/docker-compose.prod.yml exec -T nginx nginx -s reload

# Make executable
sudo chmod +x /etc/letsencrypt/renewal-hooks/post/nginx.sh

# Test renewal
sudo certbot renew --dry-run
```

## Nginx Performance Tuning

### Worker Processes

```nginx
# Set to number of CPU cores for optimal performance
worker_processes auto;  # Automatically detects CPU cores
```

### Connection Pooling

```nginx
upstream backend {
    server backend:8080;
    keepalive 32;  # Connection pooling
}
```

### Gzip Compression

```nginx
gzip on;
gzip_vary on;
gzip_proxied any;
gzip_comp_level 6;           # 1-9, higher = better compression but more CPU
gzip_min_length 1024;        # Only compress responses > 1KB
gzip_types                   # Compressible types
    text/plain
    text/css
    text/xml
    application/json
    application/javascript;
```

## Testing & Validation

### Test SSL Configuration

```bash
# Using curl
curl -v https://hospital.example.com/health

# Using openssl s_client
openssl s_client -connect hospital.example.com:443

# Check HSTS header
curl -i https://hospital.example.com | grep Strict-Transport
```

### Security Testing Tools

1. **SSL Labs SSL Test**
   - Visit: https://www.ssllabs.com/ssltest/
   - Enter: hospital.example.com
   - Get: A+ rating certification

2. **Security Headers Check**
   - Visit: https://securityheaders.com/
   - Enter: hospital.example.com
   - Verify all headers present

3. **Mozilla Observatory**
   - Visit: https://observatory.mozilla.org/
   - Enter: hospital.example.com
   - Score: 80+ recommended

### Check Nginx Configuration

```bash
# Validate syntax
docker-compose exec nginx nginx -t

# Reload configuration without restart
docker-compose exec nginx nginx -s reload

# Check running configuration
docker-compose exec nginx nginx -T
```

## Common Issues & Troubleshooting

### Certificate Not Found

```
Error: SSL_ERROR_RX_RECORD_TOO_LONG
```

**Solution**: Verify certificate path in nginx.prod.conf:
```bash
docker-compose exec nginx ls -la /etc/nginx/ssl/
```

### HSTS Not Applied

**Verify header is sent**:
```bash
curl -I https://hospital.example.com | grep Strict-Transport
```

**Note**: HSTS only applies to HTTPS. Update your nginx.conf to include:
```nginx
add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;
```

### Rate Limiting Too Strict

**Symptoms**: Getting 429 errors on legitimate requests

**Solution**: Adjust limits in nginx.prod.conf:
```nginx
# Increase burst value
limit_req zone=api_limit burst=40 nodelay;  # Higher burst
```

### Mixed Content Warnings

**Cause**: HTTPS page loading HTTP resources

**Solution**:
1. Ensure all asset URLs are HTTPS
2. Update Content-Security-Policy to block HTTP
3. Use Nginx rewrite rules to force HTTPS

```nginx
# Force HTTPS for all resources
if ($scheme != "https") {
    return 301 https://$host$request_uri;
}
```

## Security Checklist for Production

- [ ] Domain name configured in `server_name`
- [ ] Valid SSL certificate obtained (Let's Encrypt or commercial)
- [ ] Certificate paths updated in nginx.prod.conf
- [ ] CORS_ALLOWED_ORIGINS set to specific domains in .env.prod
- [ ] GIN_MODE=release in backend environment
- [ ] POSTGRES_SSL_MODE=require in production
- [ ] JWT_SECRET is 64+ characters (openssl rand -base64 64)
- [ ] Nginx configuration validated (nginx -t)
- [ ] All security headers present in responses
- [ ] HSTS header set (max-age >= 31536000)
- [ ] CSP header configured correctly
- [ ] Rate limiting active for /api/v1/staff/login
- [ ] Log rotation configured for /var/log/nginx/
- [ ] Error pages customized (don't expose server info)
- [ ] Certbot auto-renewal script created
- [ ] Test SSL certificate with SSL Labs
- [ ] Test security headers with securityheaders.com
- [ ] Load test API rate limiting
- [ ] Backup of SSL certificates created

## References

- [Nginx Documentation](https://nginx.org/en/docs/)
- [OWASP Security Headers](https://owasp.org/www-project-secure-headers/)
- [Mozilla SSL Configuration Generator](https://ssl-config.mozilla.org/)
- [HSTS Preload List](https://hstspreload.org/)
- [Content Security Policy (CSP)](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP)
- [Let's Encrypt Documentation](https://letsencrypt.org/docs/)

## Support & Questions

For issues or questions:
1. Check Nginx error logs: `docker-compose logs nginx`
2. Validate configuration: `nginx -t`
3. Review security headers: `curl -i https://hospital.example.com`
4. Check certificate: `openssl s_client -connect hospital.example.com:443`
