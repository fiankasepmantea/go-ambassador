FROM golang:1.25.5

WORKDIR /app

# binary will be $(go env GOPATH)/bin/air
RUN curl -sSfL https://raw.githubusercontent.com/air-verse/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .

CMD ["air"]