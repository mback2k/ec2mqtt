package main

import (
	"bufio"
	"fmt"
	"log"
	"runtime"

	"go.bug.st/serial"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	mode := cfg.Device.Mode
	if mode == nil {
		mode = &serial.Mode{
			BaudRate: 57600,
		}
	}

	ports, err := serial.GetPortsList()
	if err != nil {
		log.Fatal(err)
	}

	for i, port := range ports {
		log.Printf("Serial Port %d: %s\n", i, port)
	}

	port, err := serial.Open(cfg.Device.Path, mode)
	if err != nil {
		log.Fatal(cfg.Device.Path, ": ", err)
	}
	defer port.Close()

	broker := mqtt.NewClientOptions()
	broker.AddBroker(cfg.Broker.URL)
	broker.SetUsername(cfg.Broker.Username)
	broker.SetPassword(cfg.Broker.Password)
	broker.SetClientID(cfg.Device.Path[len(cfg.Device.Path)-3:])

	client := mqtt.NewClient(broker)
	token := client.Connect()
	if token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}
	defer client.Disconnect(250)

	runtime.GC()

	reader := bufio.NewReader(port)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			log.Print(err)
			break
		}
		log.Print("Received: ", line)

		data, err := parseSerialLine(line)
		if err != nil {
			log.Print(err, ":", line)
			continue
		}
		log.Printf("Decoded: %+v\n", *data)

		// Publish all sensors using the new helper function
		root := "homeassistant/sensor/ec3000_" + data.Addr
		wh := "Wh"
		energy := "energy"
		w := "W"
		power := "power"
		s := "s"
		duration := "duration"
		percent := "%"

		if err := publishSensor(client, root,
			"consumption_total", "Consumption Total",
			data.Addr, fmt.Sprintf("%d", data.ConsumptionTotal),
			&wh, &energy, "total_increasing"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"power", "Power",
			data.Addr, fmt.Sprintf("%.1f", data.Power),
			&w, &power, "measurement"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"power_max", "Power Max",
			data.Addr, fmt.Sprintf("%.1f", data.PowerMax),
			&w, &power, "measurement"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"seconds_total", "Seconds Total",
			data.Addr, fmt.Sprintf("%d", data.SecondsTotal),
			&s, &duration, "total_increasing"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"seconds_on", "Seconds On",
			data.Addr, fmt.Sprintf("%d", data.SecondsOn),
			&s, &duration, "total_increasing"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"resets", "Resets", data.Addr, fmt.Sprintf("%d", data.Resets),
			nil, nil, "total_increasing"); err != nil {

			log.Fatal(err)
		}

		if err := publishSensor(client, root,
			"reception", "Reception", data.Addr, fmt.Sprintf("%d", data.Reception),
			&percent, nil, "measurement"); err != nil {

			log.Fatal(err)
		}

		runtime.GC()
	}
}
