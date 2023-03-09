package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"time"

	"github.com/jwaldner/micro/logger/data"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	webPort  = "80"
	rpcPort  = "5001"
	mongoURL = "mongodb://mongo:27017"
	gRpcPort = "50001"
)

var client *mongo.Client

type Config struct {
	Models data.Models
}

func main() {
	// connect to mongo
	mongoClient, err := connectToMongo()

	if err != nil {
		log.Panic(err)
	}

	client = mongoClient

	// create a context in order to disconnect
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// close connection
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	app := Config{
		Models: data.New(client),
	}

	// register the RPC Server
	err = rpc.Register(new(RPCServer))
	if err != nil {
		log.Println(err)
	}
	go app.rpcListen()

	// listen for gRPC requests
	go app.gRPCListen()

	// start web server	
	log.Printf("starting logger service on port %s\n", webPort)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}


	err = srv.ListenAndServe()

	if err != nil {
		log.Panic(err)
	}

}

func(app *Config)  rpcListen() error {
	log.Printf("starting RPC server om port %s", rpcPort)
	listen, err := net.Listen("tcp",fmt.Sprintf("0.0.0.0:%s",rpcPort))
	if err != nil {
		log.Println("error listening for RPC requests",err)
		return err	
	}

	defer listen.Close()

	for {
	rpcConn, err := listen.Accept()
	if err != nil {
		continue
	}

	go rpc.ServeConn(rpcConn)
	}
}


func connectToMongo() (*mongo.Client, error) {
	// create client options
	clientOptions := options.Client().ApplyURI(mongoURL)
	clientOptions.SetAuth(options.Credential{
		// these will be environment variables in the docker compose file
		Username: "admin",
		Password: "password",
	})

	// connect
	c, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Println("error connecting", err)
		return nil, err
	}

	log.Println("Connected to mongo!")

	return c, nil
}
