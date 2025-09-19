package main

import (
	"encoding/json"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// publishSensorConfig publishes a sensor configuration to MQTT
func publishSensorConfig(client mqtt.Client, topic string, config map[string]any) error {
	bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}

	token := client.Publish(topic, 0, false, bytes)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// publishSensorState publishes a sensor state to MQTT
func publishSensorState(client mqtt.Client, topic string, value string) error {
	token := client.Publish(topic, 0, false, value)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// createBaseConfig creates a base configuration map for a sensor
func createBaseConfig(base, name, addr string) map[string]any {
	return map[string]any{
		"~":           base,
		"name":        name,
		"state_topic": "~/state",
		"unique_id":   base,
		"device": map[string]any{
			"identifiers": []string{addr},
			"name":        "EC3000 " + addr,
		},
		"origin": map[string]any{
			"name": "EC3000 " + addr,
		},
	}
}

// publishSensor publishes both config and state for a sensor
func publishSensor(client mqtt.Client, root, sensorType, name, addr, value string, unitOfMeasurement *string, deviceClass *string, stateClass string) error {
	base := root + "/" + sensorType
	config := createBaseConfig(base, name, addr)

	if unitOfMeasurement != nil {
		config["unit_of_measurement"] = *unitOfMeasurement
	}
	if deviceClass != nil {
		config["device_class"] = *deviceClass
	}
	config["state_class"] = stateClass

	if err := publishSensorConfig(client, base+"/config", config); err != nil {
		return err
	}

	return publishSensorState(client, base+"/state", value)
}
