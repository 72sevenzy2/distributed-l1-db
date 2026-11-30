package db

type RequestVoteReq struct {
	Term         uint64
	CandidateID  string
	LastLogIndex uint64
	LastLogTerm  uint64
}

type RequestVoteResp struct {
	Term        uint64
	VoteGranted bool
}

type AppendEntriesReq struct {
	Term         uint64
	LeaderID     string
	PrevLogIndex uint64
	PrevLogTerm  uint64
	Entries      []LogEntry
	LeaderCommit uint64
}

type AppendEntriesResp struct {
	Term   uint64
	Sucess bool

	// optional optimisation for faster log backtracking
	ConflictIndex uint64
	ConflictTerm  uint64
}

// NodeRPC represents an envelope to transport consensus metadata over the tcp conn.
type NodeRPC struct {
	Type string `json:"type"`

	RequestVote  *RequestVoteReq  `json:"request_vote,omitempty"`
	VoteResponse *RequestVoteResp `json:"vote_response,omitempty"`

	AppendEntries  *AppendEntriesReq  `json:"append_entries,omitempty"`
	AppendResponse *AppendEntriesResp `json:"append_response,omitempty"`
}
