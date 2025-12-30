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

type Truck interface {
	LoadCargo() error
	UnloadCargo() error
}

type NormalTruck struct {
	id    string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1
	return ErrTruckNotFound
}

func (t *NormalTruck) UnloadCargo() error {
	t.cargo -= 1
	return ErrTruckNotFound
}

type ElectriTruck struct {
	id      string
	cargo   int
	battery int
}

func (e *ElectriTruck) LoadCargo() error {
	e.cargo += 1
	e.battery -= 1

	return ErrTruckNotFound
}

func (e *ElectriTruck) UnloadCargo() error {
	e.cargo -= 1
	e.battery -= 1
	return ErrTruckNotFound
}

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck: %s")

	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("error loading cargo: %w", err)
	}

	if err := truck.UnloadCargo(); err != nil {
		return fmt.Errorf("error unloading cargo: %w", err)
	}

	return nil
}

func main() {

	nt := &NormalTruck{id: "1", cargo: 0}
	et := &ElectriTruck{id: "2", cargo: 0, battery: 2}

	if err := processTruck(nt); err != nil {
		if errors.Is(err, ErrTruckNotFound) {
			log.Fatal("TRUE")
		}
		log.Fatalf("error processing truck: %s", err)
	}

	if err := processTruck(et); err != nil {
		if errors.Is(err, ErrTruckNotFound) {
			log.Fatal("TRUE")
		}
		log.Fatalf("error processing truck: %s", err)
	}
}
