Simple example based on the original JAVA code
from HiveMQ:

https://university.hivemq.com/mqtt-professional-training/97831

To run set the values in your .env file.

MQTT_BROKER=

MQTT_USERNAME=

MQTT_PASSWORD=

INSECURE_SKIP_VERIFY=false



You have a client and a control center

The client simulates the raspberry PI in the example
In this case the PUBLISHER
It sends the sensor data


The controlCenter is the client in their example
In this case the SUBSCRIBER
It receives the sensor data


To run:

Client (publisher)
go run ./cmd/client

Control center (subscriber)
go run ./cmd/controlCenter .


