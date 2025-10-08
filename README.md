# 🔐 Go OAuth Web Service

A simple and secure OAuth web service built with Go and Gin that allows users to authenticate using Google OAuth 2.0.

## ✨ Features

- 🚀 **Google OAuth 2.0 Integration** - Secure authentication with Google
- 🔒 **Session Management** - Encrypted cookie-based session storage
- 🎨 **Clean UI** - Simple and responsive web interface
- 🛡️ **CSRF Protection** - Built-in security against cross-site request forgery
- ⚡ **Fast & Lightweight** - Built with Gin framework for high performance
- 🔧 **Easy Configuration** - Environment-based configuration

## 🚀 Quick Start

### Prerequisites

- Go 1.19 or higher
- Google Cloud Console project with OAuth 2.0 credentials

### Installation

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd go-oauth-web-service
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up Google OAuth credentials**
   - Go to [Google Cloud Console](https://console.cloud.google.com/)
   - Create a new project or select existing one
   - Enable Google+ API
   - Create OAuth 2.0 credentials
   - Add authorized redirect URI: `http://localhost:9090/auth/google/callback`

4. **Configure environment variables**
   ```bash
   cp .env.example .env
   ```
   
   Edit `.env` file with your credentials:
   ```env
   CLIENT_ID=your_google_client_id_here
   CLIENT_SECRET=your_google_client_secret_here
   CLIENT_CALLBACK_URL=http://localhost:9090/auth/google/callback
   SESSION_SECRET=your-super-secret-session-key-here-make-it-long-and-random
   ```

5. **Generate a secure session secret**
   ```bash
   openssl rand -base64 32
   ```

6. **Run the application**
   ```bash
   go run main.go
   ```

7. **Open your browser**
   Navigate to `http://localhost:9090`

## 📁 Project Structure

```
go-oauth-web-service/
├── main.go              # Main application file
├── templates/           # HTML templates
│   └── index.html      # Home page template
├── .env                # Environment variables (not in git)
├── go.mod              # Go module dependencies
├── go.sum              # Go module checksums
└── README.md           # This file
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `CLIENT_ID` | Google OAuth Client ID | ✅ |
| `CLIENT_SECRET` | Google OAuth Client Secret | ✅ |
| `CLIENT_CALLBACK_URL` | OAuth callback URL | ✅ |
| `SESSION_SECRET` | Secret key for session encryption | ✅ |

### Session Configuration

The application uses encrypted cookies for session management with the following settings:

- **Path**: `/` (available site-wide)
- **Max Age**: 7 days
- **HttpOnly**: `true` (prevents XSS attacks)
- **Secure**: `false` (set to `true` in production with HTTPS)

## 🌐 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Home page with login button |
| `GET` | `/auth/:provider` | Initiate OAuth flow |
| `GET` | `/auth/:provider/callback` | OAuth callback handler |
| `GET` | `/success` | Success page after authentication |

## 🔄 OAuth Flow

```mermaid
sequenceDiagram
    participant U as User
    participant A as Your App
    participant G as Google OAuth
    
    U->>A: Click "Sign in with Google"
    A->>A: Generate session state
    A->>G: Redirect to Google OAuth
    U->>G: Enter credentials
    G->>A: Redirect with auth code
    A->>G: Exchange code for token
    G->>A: Return access token
    A->>U: Redirect to success page
```

## 🛡️ Security Features

- **Encrypted Sessions**: All session data is encrypted using the SESSION_SECRET
- **CSRF Protection**: State parameter prevents cross-site request forgery
- **Secure Cookies**: HttpOnly cookies prevent XSS attacks
- **Environment Variables**: Sensitive data stored in environment variables

## 🚀 Production Deployment

### Security Checklist

- [ ] Set `SESSION_SECRET` to a strong, random value
- [ ] Use HTTPS in production (set `Secure: true` in session options)
- [ ] Update `CLIENT_CALLBACK_URL` to your production domain
- [ ] Set `GIN_MODE=release`
- [ ] Configure proper CORS if needed

### Environment Setup

```bash
export GIN_MODE=release
export SESSION_SECRET=$(openssl rand -base64 32)
```

## 🔍 Troubleshooting

### Common Issues

1. **"securecookie: hash key is not set"**
   - Ensure `SESSION_SECRET` is set in your `.env` file
   - Verify the secret is at least 32 characters long

2. **"goth/gothic: no SESSION_SECRET environment variable is set"**
   - Check that your `.env` file is being loaded correctly
   - Verify the `SESSION_SECRET` variable name is correct

3. **OAuth redirect mismatch**
   - Ensure the callback URL in Google Console matches your `CLIENT_CALLBACK_URL`
   - Check that the URL is exactly: `http://localhost:9090/auth/google/callback`

## 📚 Dependencies

- **[Gin](https://github.com/gin-gonic/gin)** - Web framework
- **[Goth](https://github.com/markbates/goth)** - OAuth package
- **[Gorilla Sessions](https://github.com/gorilla/sessions)** - Session management
- **[Godotenv](https://github.com/joho/godotenv)** - Environment variable loading

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Goth OAuth Package](https://github.com/markbates/goth)
- [Google OAuth 2.0 Documentation](https://developers.google.com/identity/protocols/oauth2)
