# IRCTC-Go 🚂

A Go client for IRCTC (Indian Railway Catering and Tourism Corporation) ticket booking. Built for educational purposes to learn Go, HTTP session management, and reverse engineering techniques.

## ⚠️ Disclaimer

This project is for **educational purposes only**. Using automated tools for IRCTC ticket booking may violate their Terms of Service. Use at your own risk.

## Features

- 🔐 Session management with cookie jar
- 🔑 Login with CAPTCHA handling (manual solving)
- 🔍 Train search
- 📋 Seat availability check
- 🎫 Ticket booking (UPI & IRCTC Wallet)
- 📄 PNR status check
- 🛡️ Browser fingerprint emulation

## Project Structure

```
irctc-go/
├── cmd/
│   └── main.go              # CLI application
├── internal/
│   ├── client/
│   │   ├── client.go        # HTTP client with session management
│   │   ├── auth.go          # Authentication/login flow
│   │   ├── booking.go       # Booking functionality
│   │   └── fingerprint.go   # Session fingerprint generation
│   ├── captcha/
│   │   └── captcha.go       # CAPTCHA handling
│   └── models/
│       └── models.go        # Data structures
├── go.mod
└── README.md
```

## Installation

```bash
git clone https://github.com/kish/irctc-go
cd irctc-go
go build -o irctc-go ./cmd/main.go
```

## Usage

### Login Test
```bash
./irctc-go -user YOUR_IRCTC_ID -pass YOUR_PASSWORD -action login
```

### Search Trains
```bash
./irctc-go -user YOUR_ID -pass YOUR_PASS -action search \
    -from NDLS -to BCT -date 15-01-2026 -class 3A
```

### Check PNR Status
```bash
./irctc-go -user YOUR_ID -pass YOUR_PASS -action pnr -pnr 1234567890
```

### Interactive Booking
```bash
./irctc-go -user YOUR_ID -pass YOUR_PASS -action book
```

## Technical Details

### Session Fingerprinting

IRCTC uses several techniques to identify and track sessions:

1. **greession** - Session ID header
2. **bmiession** - Device ID header
3. **Cookie-based session tracking**
4. **User-Agent validation**
5. **CAPTCHA on login**

This client mimics a real browser by:
- Generating realistic device/session IDs
- Maintaining a proper cookie jar
- Setting appropriate headers
- Following the exact login flow

### CAPTCHA Handling

Currently supports:
- Manual solving (saves image to temp file)
- ASCII art preview in terminal

Future improvements could include:
- Google Cloud Vision API integration
- Third-party CAPTCHA solving services

### Payment Flow

1. Booking initiation returns a payment request
2. For UPI: A collect request is sent to your UPI ID
3. Complete payment on your phone
4. Client polls for payment confirmation
5. Ticket is confirmed with PNR

## API Endpoints (Discovered)

| Endpoint | Purpose |
|----------|---------|
| `/authprovider/webtoken` | Login/OAuth |
| `/eticketing/protected/mapps1/loginCaptcha` | Get CAPTCHA |
| `/eticketing/protected/mapps1/altabordiginalistrains` | Train search |
| `/eticketing/protected/mapps1/avlFarenquiry` | Check availability |
| `/eticketing/protected/mapps1/bookticket` | Book ticket |
| `/eticketing/protected/mapps1/pnrenq` | PNR status |

## Known Limitations

1. **CAPTCHA** - Requires manual solving (no OCR yet)
2. **OTP** - Mobile OTP verification needed for some operations
3. **Rate Limiting** - IRCTC may block rapid requests
4. **Session Expiry** - Tokens expire, need refresh logic

## Contributing

This is a learning project. Feel free to:
- Add OCR/ML-based CAPTCHA solving
- Implement OTP handling via SMS API
- Add proxy support for IP rotation
- Improve error handling

## Resources

- [Node.js IRCTC API](https://github.com/suryavaddiraju/irctc-api) - Reference implementation
- [IRCTC Website](https://www.irctc.co.in)

## License

MIT - Use responsibly and ethically.
