FROM golang:1.26-alpine@sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOWORK=off go build -trimpath -ldflags "-s -w" -o /out/pokemon-home .

FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 home && mkdir /capture && chown home /capture
USER home
ENV HOME_HTTP_ADDR=:20200
EXPOSE 20200
COPY --from=build /out/pokemon-home /usr/local/bin/pokemon-home
ENTRYPOINT ["pokemon-home"]
