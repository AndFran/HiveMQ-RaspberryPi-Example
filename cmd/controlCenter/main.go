package main

import (
	"crypto/tls"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

const CONTROL_CENTER = "CONTROL_CENTER"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	broker := os.Getenv("MQTT_BROKER")
	username := os.Getenv("MQTT_USERNAME")
	password := os.Getenv("MQTT_PASSWORD")

	insecureSkipVerifyStr := os.Getenv("INSECURE_SKIP_VERIFY")

	insecureSkipVerify, err := strconv.ParseBool(insecureSkipVerifyStr)
	if err != nil {
		log.Fatal(err)
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker("tls://" + broker + ":8883") // TLS on 8883
	opts.SetClientID(CONTROL_CENTER)
	opts.SetUsername(username)
	opts.SetPassword(password)

	opts.SetCleanSession(false)

	tlsConfig := &tls.Config{
		InsecureSkipVerify: insecureSkipVerify,
	}
	opts.SetTLSConfig(tlsConfig)

	opts.SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Error connecting to broker: %v", token.Error())
	}
	log.Println("Connected to broker with client ID:", CONTROL_CENTER)
	log.Println("Waiting for messages")

	token := client.Subscribe("home/#", 1, func(client mqtt.Client, msg mqtt.Message) {
		fmt.Printf("Received message on topic %s: %s\n", msg.Topic(), string(msg.Payload()))
	})
	token.Wait()
	if token.Error() != nil {
		log.Fatalf("Subscribe error: %v", token.Error())
	}

	// wait for ctrl + c
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	fmt.Println("Press Ctrl-C to end control center")
	<-sigs
	fmt.Println("Bye")
}
