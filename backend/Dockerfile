FROM golang:1.27-alpine AS build
# go-sqlite3 needs cgo
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -ldflags '-s -w -extldflags "-static"' -o /app .

FROM alpine:3.22
COPY --from=build /app /usr/local/bin/app
RUN adduser -D -H -u 10001 app && install -d -o app -g app -m 700 /data
USER app
WORKDIR /data
ENV GIN_MODE=release
EXPOSE 8080
# Nauji DB failai skaitomi tik šiam vartotojui
CMD ["sh", "-c", "umask 077 && exec app"]
