FROM golang:1.24.1

WORKDIR /app

COPY . .

RUN go mod download

RUN go mod tidy

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o my-todo-app main.go

ARG PORT=7540

EXPOSE $PORT

ENV TODO_PORT=$PORT

ENV TODO_DBFILE=/data/scheduler.db

ENV TODO_PASSWORD=""

VOLUME /data

CMD ["./my-todo-app"]



