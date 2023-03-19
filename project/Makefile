
FRONT_END_BINARY=frontApp
BROKER_BINARY=brokerApp
AUTH_BINARY=authApp
LOGGER_BINARY=loggerServiceApp
MAILER_BINARY=mailerServiceApp
LISTENER_BINARY=listenerApp
VERSION=1.0.1

## up: starts all containers in the background without forcing build
up:
	@echo "Starting Docker images..."
	docker-compose up -d
	@echo "Docker images started!"

## up_build: stops docker-compose (if running), builds all projects and starts docker compose
up_build: build_broker build_auth build_logger build_mailer build_listener build_front
	@echo "Stopping docker images (if running...)"
	docker-compose down
	@echo "Building (when required) and starting docker images..."
	docker-compose up --build -d
	@echo "Docker images built and started!"

## down: stop docker compose
down:
	@echo "Stopping docker compose..."
	docker-compose down
	@echo "Done!"

## build_broker: builds the broker binary as a linux executable
build_broker:
	@echo "Building broker binary..."
	cd ../broker-service && env GOOS=linux CGO_ENABLED=0 go build -o ${BROKER_BINARY} ./cmd/api
	@echo "Done!"

## build_auth: builds the auth binary as a linux executable
build_auth:
	@echo "Building auth binary..."
	cd ../authentication-service && env GOOS=linux CGO_ENABLED=0 go build -o ${AUTH_BINARY} ./cmd/api
	@echo "Done!"

## build_logger: builds the logger binary as a linux executable
build_logger:
	@echo "Building logger binary..."
	cd ../logger-service && env GOOS=linux CGO_ENABLED=0 go build -o ${LOGGER_BINARY} ./cmd/api
	@echo "Done!"

## build_mailer: builds the mailer binary as a linux executable
build_mailer:
	@echo "Building mailer binary..."
	cd ../mail-service && env GOOS=linux CGO_ENABLED=0 go build -o ${MAILER_BINARY} ./cmd/api
	@echo "Done!"

## build_listener: builds the listener binary as a linux executable
build_listener:
	@echo "Building listener binary..."
	cd ../listener-service && env GOOS=linux CGO_ENABLED=0 go build -o ${LISTENER_BINARY} .
	@echo "Done!"


## build_front: builds the front end binary
build_front:
	@echo "Building front end binary..."
	cd ../front-end && env CGO_ENABLED=0 go build -o ${FRONT_END_BINARY} ./cmd/web
	@echo "Done!"

## start: starts the front end
start: build_front
	@echo "Starting front end"
	cd ../front-end && ./${FRONT_END_BINARY} &

## stop: stop the front end
stop:
	@echo "Stopping front end..."
	@-pkill -SIGTERM -f "./${FRONT_END_BINARY}"
	@echo "Stopped front end!"

push_auth:
	@echo "Pushing auth ..."
	cd ../authentication-service && docker build -f authentication-service.dockerfile -t unixjoe/authentication-service:${VERSION} .
	docker push unixjoe/authentication-service:${VERSION}
	@echo "Done!"	

push_broker:
	@echo "Pushing broker ..."
	cd ../broker-service &&  docker build -f broker-service.dockerfile -t unixjoe/broker-service:${VERSION} .
	docker push unixjoe/broker-service:${VERSION}
	@echo "Done!"	

push_listener:
	@echo "Pushing listener ..."
	cd ../listener-service &&  docker build -f listener-service.dockerfile -t unixjoe/listener-service:${VERSION} .
	docker push unixjoe/listener-service:${VERSION}
	@echo "Done!"

push_logger:
	@echo "Pushing logger ..."
	cd ../logger-service &&  docker build -f logger-service.dockerfile -t unixjoe/logger-service:${VERSION} .
	docker push unixjoe/logger-service:${VERSION}
	@echo "Done!"

push_mail:
	@echo "Pushing mail ..."
	cd ../mail-service && docker build -f mail-service.dockerfile -t unixjoe/mail-service:${VERSION} .
	docker push unixjoe/mail-service:${VERSION}
	@echo "Done!"


push_front:
	@echo "Pushing front end ..."
	cd ../front-end &&  docker build -f front-end.dockerfile -t unixjoe/front-end:${VERSION} .
	docker push unixjoe/front-end:${VERSION}
	@echo "Done!"

push_caddy:
	@echo "Pushing caddy ..."
	docker build -f caddy.dockerfile -t unixjoe/micro-caddy:${VERSION} .
	docker push unixjoe/micro-caddy:${VERSION}
	@echo "Done!"


## push_services tags & pushes the images to docker hub
push_services:  push_auth push_broker push_listener push_logger push_mail push_front push_caddy  
	@echo "Docker images pushed!"
