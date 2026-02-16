# Build
FROM golang:latest AS builder

RUN mkdir /app 

ADD . /app/ 
WORKDIR /app 

COPY . .
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o LinkShotener ./


# Run
FROM alpine:3.19

RUN mkdir /app 
WORKDIR /app

COPY --from=builder ./app/LinkShotener .
COPY ./DAL/models/CreateDB.sql .
COPY ./DAL/models/CreateLinksTable.sql .

EXPOSE 8080

# put "file" instead of "postgres"to change storage option
# then build
CMD ./LinkShotener -storage=$STORAGE_TYPE