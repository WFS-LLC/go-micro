
go get github.com/go-chi/chi/v5
go get github.com/go-chi/chi/v5/middleware
go get github.com/go-chi/cors

## a note on ports in compose
...
ports:
      - "8080:8081"
- the port I want to expose ':' the port the service actually listens on
- syntax is outsidePort:insidePort, where outsidePort is a port on your local machine, and insidePort is a port for a service inside of docker.

 # runs the service from the service root folder...
 go run ./cmd/web
 go run ./cmd/api

 # tests the post, get
 curl -X POST http://localhost:8080
 
 


   curl -X POST http://localhost:80


  ## make
  - make up_build
  - make up 
  - make down
  - make start # starts the front-end
  -  

# go work
- go work use ./auth
- 
- 
- -service
- go work use ./logger-service
- go work use ./mail-service
- go work use ./listener-service

mongoDb
- go get go.mongodb.org/mongo-driver/mongo
- go get go.mongodb.org/mongo-driver/mongo/options
- 


## mailhog
- http://localhost:8025/

#rabbitmq
- go get github.com/rabbitmq/amqp091-go

# grpc
- go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.27
- go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2

# protoc command
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative logs.proto
