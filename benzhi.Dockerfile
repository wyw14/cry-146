FROM golang:1.26.2
WORKDIR /app
ENV GOPROXY=off GOSUMDB=off
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN go build -mod=vendor -o /app/columnflow ./cmd/columnflow
EXPOSE 21246
CMD ["/app/columnflow"]
