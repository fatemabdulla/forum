# Forum
A functional web forum built in go that allows users to communicate through posts and comments.

## Pre-Requirements
- Go 1.20 or higher
- Go dependencies
- Docker

## Features
- User authentication through secure password hashing and cookie-based sessions
- Post & comment creation
- Categorized posts
- Users can like or dislike comments and posts
- Session management 

## Usage
1. Build the container image
```bash
docker build -t forum
```

2. Run the container image
```bash
docker run -p 8080:8080 forum
```