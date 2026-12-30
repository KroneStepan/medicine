FROM golang:1.27.5-alpine AS init
WORKDIR /app
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o medicine-go ./cmd/api

FROM alpine:3.15
WORKDIR /app
COPY --from=init /app/medicine-go .
RUN apk add --no-cache tzdata
ENV TZ=Europe/Moscow
CMD [ "./medicine-go" ]