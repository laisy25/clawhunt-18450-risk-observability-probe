FROM golang:1.22-bookworm
WORKDIR /app
COPY risk_engine /app/risk_engine
RUN cd /app/risk_engine && go build -mod=vendor -o bin/risk_engine ./cmd/risk_engine
