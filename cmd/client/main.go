package main

import (
	"crypto/tls"
	"github.com/AndFran/HiveMQ-RaspberryPi-Example/internal"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	// go mod tidy
	//	mqtt "github.com/eclipse/paho.mqtt.golang"
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	clientID, err := internal.GetMacAddress()
	if err != nil {
		log.Fatal(err)
	}

	broker := os.Getenv("MQTT_BROKER")
	username := os.Getenv("MQTT_USERNAME")
	password := os.Getenv("MQTT_PASSWORD")
	insecureSkipVerifyStr := os.Getenv("INSECURE_SKIP_VERIFY")

	insecureSkipVerify, err := strconv.ParseBool(insecureSkipVerifyStr)
	if err != nil {
		log.Fatal(err)
	}

	options := mqtt.NewClientOptions()
	options.AddBroker("tls://" + broker + ":8883") // TLS + port 8883
	options.SetClientID(clientID)
	options.SetUsername(username)
	options.SetPassword(password)

	tlsConfig := &tls.Config{
		InsecureSkipVerify: insecureSkipVerify,
	}
	options.SetTLSConfig(tlsConfig)

	options.SetWill("home/will", "sensor gone", 1, false)

	client := mqtt.NewClient(options)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Error connecting to broker: %v", token.Error())
	}
	log.Println("Finally connected with client ID:", clientID)

	// set timer
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		// PUB brightness
		brightness := internal.GetBrightness()
		token := client.Publish("home/brightness", 1, false, brightness)
		token.Wait()
		if token.Error() != nil {
			log.Println("Publish error brightness:", token.Error())
		} else {
			log.Println("Published brightness:", string(brightness))
		}

		<-ticker.C

		// PUB temperature
		temp := internal.GetTemperature()
		token = client.Publish("home/temperature", 1, false, temp)
		token.Wait()
		if token.Error() != nil {
			log.Println("Publish error temperature:", token.Error())
		} else {
			log.Println("Published temperature:", string(temp))
		}

		<-ticker.C
	}

}
