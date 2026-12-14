// Package billing counts seats against plan limits.
package billing

type Plan struct {
	Name     string
	MaxSeats int
}

var (
	Free = Plan{Name: "free", MaxSeats: 5}
	Team = Plan{Name: "team", MaxSeats: 50}
)

// CanAddSeat reports whether an organization on plan p with used seats can add one more.
func CanAddSeat(p Plan, used int) bool { return used < p.MaxSeats }
