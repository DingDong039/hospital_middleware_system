# Security Headers & CORS Configuration

## Overview
This document describes the security headers and CORS configuration implemented in the Hospital Middleware System.

## Security Headers

### Implemented Headers

#### 1. **X-Content-Type-Options: nosniff**
- **Purpose**: Prevents MIME type sniffing attacks
- **Effect**: Forces browser to respect declared content-type
- **Impact**: Protects against malicious file uploads

#### 2. **X-Frame-Options: DENY**
- **Purpose**: Prevents clickjacking attacks
- **Effect**: Prevents site from being loaded in iframe
- **Impact**: Protects against UI redressing attacks

#### 3. **X-XSS-Protection: 1; mode=block**
- **Purpose**: Enables browser XSS filter
- **Effect**: Blocks page if XSS attack is detected
- **Impact**: Provides fallback protection in older browsers

#### 4. **Strict-Transport-Security (HSTS)**
```
max-age=31536000; includeSubDomains; preload
```
- **Purpose**: Enforces HTTPS-only communication
- **Effect**: Browser will refuse HTTP connections for 1 year
- **Impact**: Prevents man-in-the-middle attacks and downgrade attacks
- **Note**: `preload` flag allows HSTS Preload List inclusion

#### 5. **Content-Security-Policy (CSP)**
```
default-src 'self';
script-src 'self';
style-src 'self' 'unsafe-inline';
img-src 'self' data: https:;
font-src 'self';
connect-src 'self'
```
- **Purpose**: Controls which resources can be loaded
- **Effect**: Prevents inline scripts and external resource injection
- **Impact**: Mitigates XSS and data exfiltration attacks
- **Note**: `style-src 'unsafe-inline'` may be needed for Tailwind CSS (consider using nonce for production)

#### 6. **Referrer-Policy: strict-origin-when-cross-origin**
- **Purpose**: Controls referrer information leakage
- **Effect**: Only sends referrer to same-origin requests
- **Impact**: Prevents sensitive information in URL from leaking to third parties

#### 7. **Permissions-Policy**
```
geolocation=(), microphone=(), camera=()
```
- **Purpose**: Disables unnecessary browser features
- **Effect**: Prevents requests for location, microphone, camera access
- **Impact**: Reduces attack surface

## CORS Configuration

### Current Implementation
Located in `internal/middleware/cors.go`:

```go
// Echoes back the request origin (allows all origins)
c.Header("Access-Control-Allow-Origin", origin)

// Allowed HTTP methods
c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")

// Allowed request headers
c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

// Exposed response headers
c.Header("Access-Control-Expose-Headers", "Content-Length, Authorization")

// Allow credentials (JWT token in header)
c.Header("Access-Control-Allow-Credentials", "true")

// Cache preflight for 1 hour
c.Header("Access-Control-Max-Age", "3600")
```

### Development vs Production

#### Development (Current)
- ✅ Allows all origins (echoes request origin)
- ✅ Suitable for local development with separate frontend/backend ports
- ⚠️ **NOT SECURE FOR PRODUCTION**

#### Production (Recommended)
Create environment-based configuration:

```go
// In config.go
type Config struct {
    CORS struct {
        AllowedOrigins []string
        Environment    string
    }
}

// In cors.go
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        origin := c.Request.Header.Get("Origin")

        // Validate origin against allowlist
        if isAllowedOrigin(origin) {
            c.Header("Access-Control-Allow-Origin", origin)
        }
        // ... rest of headers
    }
}
```

**Example production setup in `.env.prod`:**
```
CORS_ALLOWED_ORIGINS=https://hospital.example.com,https://admin.hospital.example.com
```

## Authentication & Cookie Security

### Current Implementation ✅
- **Method**: JWT Bearer Token in Authorization header
- **Token Storage**: Client-side (localStorage/sessionStorage)
- **Advantages**:
  - Stateless - no server session storage needed
  - Secure - doesn't use cookies vulnerable to CSRF
  - RESTful friendly

### Cookie Flags (If Cookies Were Used)
For reference, if cookie-based auth was used, these flags would be required:

```go
c.SetCookie(
    "token",              // name
    tokenValue,           // value
    3600,                 // maxAge (1 hour)
    "/",                  // path
    "localhost",          // domain
    true,                 // secure (HTTPS only)
    true,                 // httpOnly (no JavaScript access)
)
```

**Flags explained:**
- `Secure`: Only sent over HTTPS (prevents MITM)
- `HttpOnly`: Inaccessible to JavaScript (prevents XSS theft)
- `SameSite=Strict`: Only sent for same-site requests (prevents CSRF)

## Testing Security Headers

### Using curl
```bash
curl -i https://api.hospital.example.com/health
```

### Using online tools
- [Security Headers](https://securityheaders.com/)
- [Mozilla Observatory](https://observatory.mozilla.org/)
- [Qualys SSL Labs](https://www.ssllabs.com/ssltest/)

### Expected Output
```
HTTP/2 200
x-content-type-options: nosniff
x-frame-options: DENY
x-xss-protection: 1; mode=block
strict-transport-security: max-age=31536000; includeSubDomains; preload
content-security-policy: default-src 'self'; ...
referrer-policy: strict-origin-when-cross-origin
permissions-policy: geolocation=(), microphone=(), camera=()
```

## Configuration Checklist

### Development ✅
- [x] Security headers applied
- [x] JWT Bearer token authentication
- [x] CORS allows all origins (for local development)
- [x] No password logging
- [x] No sensitive data in error messages

### Before Production 🔒
- [ ] Change `CORS_ALLOWED_ORIGINS` to specific domains
- [ ] Enable `CORS_ALLOW_CREDENTIALS` only if needed
- [ ] Set `GIN_MODE=release`
- [ ] Ensure `JWT_SECRET` is 64+ characters
- [ ] Enable `POSTGRES_SSL_MODE=require`
- [ ] Review CSP policy for your frontend
- [ ] Get HSTS Preload List approval (optional but recommended)
- [ ] Enable rate limiting in Nginx/reverse proxy
- [ ] Set up HTTPS with valid SSL certificate
- [ ] Test with security scanning tools

## References
- [OWASP Security Headers](https://owasp.org/www-project-secure-headers/)
- [MDN HTTP Headers Reference](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers)
- [CSP Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP)
- [HSTS Preload List](https://hstspreload.org/)
