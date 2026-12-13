package feature_test

import (
	"testing"

	"app/tests"
)

func TestElPanelSeSirveEnCualquierRuta(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertSee(`<div id="root"></div>`)
	client.Get("/inv/almacenes").AssertOK().AssertSee(`<div id="root"></div>`)
}
