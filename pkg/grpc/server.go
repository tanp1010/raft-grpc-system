package grpc

import (
    "context"
    "log"
    "net"

    "google.golang.org/grpc"
    pb "raft-grpc-system/api/raftpb"
    "raft-grpc-system/pkg/raft"
)

type RaftService struct {
    pb.UnimplementedRaftServiceServer
    raftNode *raft.RaftNode
}

func NewServer(rn *raft.RaftNode) *RaftService {
    return &RaftService{raftNode: rn}
}

func (s *RaftService) Start(address string) {
    lis, err := net.Listen("tcp", address)
    if err != nil {
        log.Fatalf("[gRPC] Failed to listen: %v", err)
    }

    grpcServer := grpc.NewServer()
    pb.RegisterRaftServiceServer(grpcServer, s)

    log.Printf("[gRPC] Server started at %s", address)
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("[gRPC] Failed to serve: %v", err)
    }
}

// Example placeholder for AppendEntries RPC
func (s *RaftService) AppendEntries(ctx context.Context, req *pb.AppendEntriesRequest) (*pb.AppendEntriesResponse, error) {
    log.Printf("[gRPC] Received AppendEntries from Leader %s", req.LeaderId)
    // TODO: handle AppendEntries logic
    return &pb.AppendEntriesResponse{
        Term:    int32(s.raftNode.CurrentTerm),
        Success: true,
    }, nil
}

// Example placeholder for RequestVote RPC
func (s *RaftService) RequestVote(ctx context.Context, req *pb.RequestVoteRequest) (*pb.RequestVoteResponse, error) {
    log.Printf("[gRPC] Received RequestVote from Candidate %s", req.CandidateId)
    // TODO: handle RequestVote logic
    return &pb.RequestVoteResponse{
        Term:        int32(s.raftNode.CurrentTerm),
        VoteGranted: true,
    }, nil
}
