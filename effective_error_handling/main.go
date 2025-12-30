package main

import (
	"errors"
	"fmt"
	"log"
)

var (
	ErrNotImplemented = errors.New("error not implemented")
	ErrTruckNotFound  = errors.New("truck not found")
)

type Truck struct {
	id string
}

func (t *Truck) LoadCargo() error {
	return ErrTruckNotFound
}

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck: %s", truck.id)

	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("error loading cargo: %w", err)
	}

	return nil
}

func main() {

	trucks := []Truck{{"truck-1"}, {"truck-2"}, {"truck-3"}}

	for _, truck := range trucks {
		err := processTruck(truck)

		if err != nil {
			if errors.Is(err, ErrNotImplemented) {

			}
			log.Fatalf("error processing truck: %s", err)

		}

		if err := processTruck(truck); err != nil {
			if errors.Is(err, ErrTruckNotFound) {
				log.Fatal("TRUE")
			}
			log.Fatalf("error processing truck: %s", err)
		}
	}

}
