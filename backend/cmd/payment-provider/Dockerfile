FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /provider ./cmd/payment-provider

FROM alpine:3.22
COPY --from=build /provider /provider
CMD ["/provider"]