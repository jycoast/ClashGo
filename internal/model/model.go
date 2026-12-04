package model

type Settings struct {
	Source   string `json:"source"`
	Port     int    `json:"port"`
	TestURL  string `json:"test_url,omitempty"`
	Override string `json:"override,omitempty"`
}

const DefaultTestURL = "https://www.gstatic.com/generate_204"

type DelayResult struct {
	Node         string
	Milliseconds uint16
	Status       string // testing, success, timeout, failed, skipped
}

type Snapshot struct {
	Running, Proxy, Recovery bool
	Groups                   []ProxyGroup
	Connections              []Connection
	Mode, Version, Logs      string
	Up, Down                 int64
}

type ProxyGroup struct {
	Name string
	Type string   `json:"type"`
	Now  string   `json:"now"`
	All  []string `json:"all"`
}

type Connection struct {
	ID       string `json:"id"`
	Metadata struct {
		Host            string `json:"host"`
		DestinationIP   string `json:"destinationIP"`
		DestinationPort string `json:"destinationPort"`
		Network         string `json:"network"`
	} `json:"metadata"`
}
