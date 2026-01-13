# ---------- Build stage ----------
    FROM golang:1.25.5-bookworm AS build

    WORKDIR /app
    
    COPY go.mod go.sum ./
    RUN go mod download
    
    COPY . .
    
    RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
        go build -o app ./cmd/server
    
    
    # ---------- Runtime stage ----------
    FROM gcr.io/distroless/base-debian12
    
    WORKDIR /app
    
    COPY --from=build /app/app .
    
    EXPOSE 8080
    
    CMD ["./app"]