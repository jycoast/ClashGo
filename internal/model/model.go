package model

type Settings struct {
	Core   string `json:"core"`
	Source string `json:"source"`
	Port   int    `json:"port"`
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
