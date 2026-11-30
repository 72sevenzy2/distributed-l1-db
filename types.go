package db

import (
	"encoding/json"
	"errors"
	"sync"
	"time"
)

type Role uint8 // small integer which dictates a nodes role.

// Represents a nodes role, either an follower or leader, Candidate for new leader node.
const (
	Leader    Role = iota // 0
	Follower              // 1
	Candidate             // 2
)

type CmdType interface {
	ValueType | any
}

type LogEntry struct {
	Term    uint64          `json:"term"`
	Command json.RawMessage `json:"command"`
}

// Command defines the details of the commands that will be processed by follower nodes after the leader node.
type Command[T CmdType] struct {
	Type string
	// NodeID will be used for heartbeat checks.
	NodeID string

	Key   string
	Value T

	TTL time.Duration

	Term      uint64
	GivenVote bool
	Role      Role
}

// Peer represents a nodes heartbeat meta data for failure alert detection.
type Peer struct {
	LastSeen time.Time
	Alive    bool
}

// a node represents an database instance.
type Node struct {
	lock sync.RWMutex

	ID       string
	Addr     string
	NodeRole Role

	// Replicas represent a string array of existing nodes addresses.
	Replicas []string
	Peers    map[string]*Peer

	DB *DB

	// new leader node election configs.

	// currentTerm acts as a version of the most recent leader election that has occured (or none by default.)
	// prevents previous leaders from being the leading node which causes follower nodes to replicate stale information.
	currentTerm uint64
	votedFor    string
	log         []LogEntry

	// volatile consensus state
	commitIndex uint64
	lastApplied uint64

	// volatile leader node state
	nextIndex  map[string]uint64
	matchIndex map[string]uint64

	// election lifetime management
	electionTimeout time.Time
}

// arbitrary errors for db.go
var (
	InvalidInputErr     = errors.New("invalid input.")
	KeyAlreadyExistsErr = errors.New("key already exists.")
	KeyDoesNotExistErr  = errors.New("key does not exist.")
)
