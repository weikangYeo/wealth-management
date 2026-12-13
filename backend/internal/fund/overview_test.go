package fund

import (
	"testing"

	"github.com/cockroachdb/apd/v3"
)

// test overview.go getTotatUnit()
func TestGetTotalUnit(t *testing.T) {
	given := []Txn{
		{
			FundCode: "F123",
			Unit:     *apd.New(100, 0),
		},
		{
			FundCode: "F123",
			Unit:     *apd.New(200, 0),
		},
	}
	expected := apd.New(300, 0)
	actual, err := getTotalUnit(given)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Cmp(expected) != 0 {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestGetTotalAmount(t *testing.T) {
	given := []Txn{
		{
			FundCode:    "F123",
			TotalAmount: *apd.New(100, 0),
		},
		{
			FundCode:    "F123",
			TotalAmount: *apd.New(200, 0),
		},
	}
	expected := apd.New(300, 0)
	actual, err := getTotalAmount(given)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Cmp(expected) != 0 {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestGetTotalNav(t *testing.T) {
	givenTotalUnit := apd.New(300, 0)
	givenLastPrice := apd.New(25, -1)
	expected := apd.New(750, 0)
	actual, err := getTotalNav(givenTotalUnit, givenLastPrice)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Cmp(expected) != 0 {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

func TestGetRoi(t *testing.T) {
	givenTotalNav := apd.New(1000, 0)
	givenTotalAmount := apd.New(500, 0)
	expected := apd.New(1, 0)
	actual, err := getRoi(givenTotalNav, givenTotalAmount)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Cmp(expected) != 0 {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}
