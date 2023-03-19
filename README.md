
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


 curl -X POST http://backend
 
 curl -X POST http://localhost:80

$params = @{
 
}

Invoke-WebRequest -Uri http://backend -Method POST -Body $params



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

# protoc command server
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative logs.proto


# protoc command server [from the logs folder in the broker]
# [the command is the same, just run in the client folder]
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative logs.proto


# Swarm
[](https://hub.docker.com)

# build & tag images
- in the folders where each image is:
- docker build -f logger-service.dockerfile -t unixjoe/logger-service:1.0.0 .
- docker push unixjoe/logger-service:1.0.0
- # docker swarm init initializes docker swarm
- docker swarm init
- docker stack deploy -c swarm.yml my_micros
- # docker service ls lists the services
- docker service ls 
- # docker swarm leave --force closes them
-  docker swarm leave --force
-  # Scale
-  docker service scale my_micros_logger-service=3
-  # Update updates one service at a time to make sure there is little or no down time 
-  scale the service to 2 instances [for example]
-  docker build -f logger-service.dockerfile -t unixjoe/logger-service:1.0.1 .
-  docker service update --image unixjoe/logger-service:1.0.1 my_micros_logger-service
-  # Roll Back
-  docker service update --image unixjoe/logger-service:1.0.0 my_micros_logger-service
-   # Remove the swarm
-   docker stack rm my_micros

# BACKEND SETUP
- # From the terminal add backend to local host
- [edit hosts file](https://www.udemy.com/course/working-with-microservices-in-go/learn/lecture/31872452#questions) 
- sudo vi /etc/hosts
-  ping backend from terminal [should return localhost]
-  ping backend
-  # bring up the swarm
-  # docker swarm init [if you have left the swarm]
-  docker swarm init
-  docker stack deploy -c swarm.yml my_micros






