package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/jwaldner/micro/listener/event"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct{}

func main() {

	// try to connect to rabbitMQ
	rabbitConn, err := connect()
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	defer rabbitConn.Close()

	// start listening for messages
	log.Println("listening for and consuming rabbitMQ messages")

	// create a consumer
	consumer, err := event.NewConsumer(rabbitConn)
	if err != nil {
		panic(err)
	}

	// watch the queue and consume events for a 'topic'
	err = consumer.Listen([]string{"log.DEBUG", "log.INFO", "log.WARN", "log.ERROR"})
	if err != nil {
		log.Println(err)
	}
}

func connect() (*amqp.Connection, error) {
	var counts int64
	var backOff = 1 * time.Second
	var connection *amqp.Connection

	// don't continue until rabbit is ready
	for {
		c, err := amqp.Dial("amqp://guest:guest@rabbitmq")
		if err != nil {
			fmt.Println("rabbitMQ not yet ready...")
			counts++
		} else {
			log.Println("connected to rabbitMQ!")
			connection = c
			break
		}

		if counts > 5 {
			fmt.Println(err)
			return nil, err
		}

		backOff = time.Duration(math.Pow(float64(counts), 2)) * time.Second
		log.Println("backing off...")
		time.Sleep(backOff)
		continue
	}

	return connection, nil
}
