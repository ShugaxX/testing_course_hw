package data

var Statuses = []string{"CREATED", "PAID", "COOKING", "OUT_FOR_DELIVERY", "DELIVERED"}

var FirstNotCancelled = 3

var StatusesToIndex = map[string]int{
	"CREATED":          0,
	"PAID":             1,
	"COOKING":          2,
	"OUT_FOR_DELIVERY": 3,
	"DELIVERED":        4,
}
