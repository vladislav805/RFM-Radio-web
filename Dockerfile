FROM golang:1.26-alpine AS build
RUN apk add --no-cache make
WORKDIR /src
COPY Makefile go.mod *.go ./
COPY public/ public/
RUN make build-release

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /src/build/release/rfm-web /rfm-web
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/rfm-web"]
