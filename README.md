# Auth Service

An authentication and authorization service built
from first principles using Go.

The goal is to understand authentication systems
internally and gradually build a production-grade
backend.

## Current Features

- HTTP server using Go's standard library
- User registration API
- In-memory user storage
- Thread-safe storage using mutexes
- Password hashing and verification using bcrypt
- Duplicate email detection
- Basic input validation
- Random user ID generation

## Tech Stack

- Go
- net/http
- bcrypt

## Getting Started

go mod download
go run .

## API Endpoints

| Method | Endpoint  | Description       |
|--------|-----------|-------------------|
| GET    | /health   | Health check      |
| POST   | /register | Register new user |

## Roadmap

- [x] HTTP server
- [x] In-memory user storage
- [x] Password hashing
- [x] User registration
- [ ] User login
- [ ] PostgreSQL integration
- [ ] Session-based authentication
- [ ] JWT authentication
- [ ] Role-based authorization
- [ ] Redis session management
- [ ] Security improvements
- [ ] Testing and Docker

## Current Limitations

This is a learning-stage implementation and is
not production-ready. Registered users are lost
when the server restarts.