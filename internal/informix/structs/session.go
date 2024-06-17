package structs

type Session struct {
	SessionID       int
	PID             int
	User            string
	Application     string
	ConnectionState string
	Operation       string
	CPU             float64
	Memory          int
	BufferReads     int
	BufferWrites    int
	ExLockCount     int
	Databse         string
	Hostname        string
	IdleConnection  bool
	SQL             string
}
