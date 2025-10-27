package raftpb

import (
    proto "google.golang.org/protobuf/proto"
    reflect "reflect"
    sync "sync"
)

type AppendEntriesRequest struct {
    LeaderId      string      `protobuf:"bytes,1,opt,name=leader_id,json=leaderId,proto3" json:"leader_id,omitempty"`
    Term          int32       `protobuf:"varint,2,opt,name=term,proto3" json:"term,omitempty"`
    Entries       []*LogEntry `protobuf:"bytes,3,rep,name=entries,proto3" json:"entries,omitempty"`
    PrevLogIndex  int32       `protobuf:"varint,4,opt,name=prev_log_index,json=prevLogIndex,proto3" json:"prev_log_index,omitempty"`
    PrevLogTerm   int32       `protobuf:"varint,5,opt,name=prev_log_term,json=prevLogTerm,proto3" json:"prev_log_term,omitempty"`
    LeaderCommit  int32       `protobuf:"varint,6,opt,name=leader_commit,json=leaderCommit,proto3" json:"leader_commit,omitempty"`
}

type AppendEntriesResponse struct {
    Term    int32 `protobuf:"varint,1,opt,name=term,proto3" json:"term,omitempty"`
    Success bool  `protobuf:"varint,2,opt,name=success,proto3" json:"success,omitempty"`
}

type RequestVoteRequest struct {
    CandidateId    string `protobuf:"bytes,1,opt,name=candidate_id,json=candidateId,proto3" json:"candidate_id,omitempty"`
    Term           int32  `protobuf:"varint,2,opt,name=term,proto3" json:"term,omitempty"`
    LastLogIndex   int32  `protobuf:"varint,3,opt,name=last_log_index,json=lastLogIndex,proto3" json:"last_log_index,omitempty"`
    LastLogTerm    int32  `protobuf:"varint,4,opt,name=last_log_term,json=lastLogTerm,proto3" json:"last_log_term,omitempty"`
}

type RequestVoteResponse struct {
    Term         int32 `protobuf:"varint,1,opt,name=term,proto3" json:"term,omitempty"`
    VoteGranted  bool  `protobuf:"varint,2,opt,name=vote_granted,json=voteGranted,proto3" json:"vote_granted,omitempty"`
}

type LogEntry struct {
    Term    int32  `protobuf:"varint,1,opt,name=term,proto3" json:"term,omitempty"`
    Command string `protobuf:"bytes,2,opt,name=command,proto3" json:"command,omitempty"`
}
