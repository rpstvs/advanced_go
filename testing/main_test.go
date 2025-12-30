package main

import (
	"errors"
	"testing"
)

func TestMain(t *testing.T) {

	t.Run("process truck", func(t *testing.T) {
		t.Run("should load and unload truck", func(t *testing.T) {
			nt := &NormalTruck{id: "1", cargo: 0}
			et := &ElectriTruck{id: "2", cargo: 0, battery: 2}

			if err := processTruck(nt); err != nil {
				if errors.Is(err, ErrTruckNotFound) {
					t.Fatal("TRUE")
				}
				t.Fatalf("error processing truck: %s", err)
			}

			if err := processTruck(et); err != nil {
				if errors.Is(err, ErrTruckNotFound) {
					t.Fatal("TRUE")
				}
				t.Fatalf("error processing truck: %s", err)
			}

			if nt.cargo != 0 {
				t.Fatal("Normal truck cargo should be 0")
			}

			if et.battery != -2 {
				t.Fatalf("battery should be -2")
			}
		})
	})
}
