FROM docker.io/library/golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /out/githubcrawler ./cmd

FROM docker.io/library/alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=build /out/githubcrawler /app/githubcrawler

EXPOSE 8080

ENTRYPOINT ["/app/githubcrawler"]
CMD ["-port", ":8080"]
