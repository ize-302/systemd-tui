// Package enums
package enums

type LoadStatus string

const (
	Loaded   LoadStatus = "loaded"
	NotFound LoadStatus = "not-found"
)

type ActiveStatus string

const (
	Active   ActiveStatus = "active"
	Inactive ActiveStatus = "inactive"
)

type SubStatus string

const (
	Running SubStatus = "running"
	Dead    SubStatus = "dead"
	Exited  SubStatus = "exited"
	Failed  SubStatus = "failed"
)

type Unit struct {
	Name        string
	Load        LoadStatus
	Active      ActiveStatus
	Sub         SubStatus
	Description string
}
