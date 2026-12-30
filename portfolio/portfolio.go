// Package portfolio generates synthetic rental portfolios and stores them.
package portfolio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

var Categories = []string{"plumbing", "hvac", "electrical", "appliance", "pest", "general"}

// Portfolio holds rows that refer to each other by slice index, so it has no
// database IDs until Replace stores it.
type Portfolio struct {
	Config     Config
	Properties []Property
	Units      []Unit
	Tenants    []Tenant
	Leases     []Lease
	Vendors    []Vendor
	Contracts  []Contract
	Tickets    []Ticket
	Planted    Planted
}

type Property struct {
	Ref, Name, Address string
	BuiltYear          int
	AcquiredAt         time.Time
}

type Unit struct {
	Ref      string
	Property int
	Label    string
	Bedrooms int
	AddedAt  time.Time
}

type Tenant struct {
	Ref, Name string
	JoinedAt  time.Time
}

type Lease struct {
	Ref       string
	Unit      int
	Tenants   []int
	StartsAt  time.Time
	EndsAt    time.Time
	RentCents int64
}

type Vendor struct {
	Ref, Name, Trade string
	OnboardedAt      time.Time
}

type Contract struct {
	Property, Vendor int
	StartsAt         time.Time
	EndsAt           *time.Time
}

type Ticket struct {
	Ref                string
	Unit               int
	Category           string
	Severity           int
	Title, Description string
	OpenedAt           time.Time
	Vendor             *int
	AssignedAt         *time.Time
	ResolvedAt         *time.Time
}

// Planted records the patterns the generator hid, as ground truth for tests.
type Planted struct {
	RecurringUnits    []Pattern
	ClusterProperties []Pattern
	WeakVendors       []string
}

type Pattern struct {
	Ref, Category string
}

func (p Portfolio) Fingerprint() string {
	encoded, err := json.Marshal(p)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(encoded)

	return hex.EncodeToString(sum[:])
}
