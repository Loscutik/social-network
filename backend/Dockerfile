FROM golang:1.21

WORKDIR /backend

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

# exposing port 8000 for frontend
EXPOSE 8000 

# CGO is enabled for SQLite3 to run
RUN CGO_ENABLED=1 GOOS=linux go build -o /backend-root


CMD ["/backend"]

CMD ["go", "run", "."]