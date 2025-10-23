FROM golang:1.25

WORKDIR /app

# Copy seluruh source code (termasuk go.mod & go.sum)
COPY . .

# Build binary
RUN go build -o app .

ENV APP_PORT=8081
EXPOSE $APP_PORT

ENTRYPOINT ["./app"]
