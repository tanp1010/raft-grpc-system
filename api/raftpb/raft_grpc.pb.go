package raftpb

import (
    context "context"
    grpc "google.golang.org/grpc"
)

type RaftServiceClient interface {
    AppendEntries(ctx context.Context, in *AppendEntriesRequest, opts ...grpc.CallOption) (*AppendEntriesResponse, error)
    RequestVote(ctx context.Context, in *RequestVoteRequest, opts ...grpc.CallOption) (*RequestVoteResponse, error)
}

type raftServiceClient struct {
    cc grpc.ClientConnInterface
}

func NewRaftServiceClient(cc grpc.ClientConnInterface) RaftServiceClient {
    return &raftServiceClient{cc}
}

func (c *raftServiceClient) AppendEntries(ctx context.Context, in *AppendEntriesRequest, opts ...grpc.CallOption) (*AppendEntriesResponse, error) {
    out := new(AppendEntriesResponse)
    err := c.cc.Invoke(ctx, "/raftpb.RaftService/AppendEntries", in, out, opts...)
    if err != nil {
        return nil, err
    }
    return out, nil
}

func (c *raftServiceClient) RequestVote(ctx context.Context, in *RequestVoteRequest, opts ...grpc.CallOption) (*RequestVoteResponse, error) {
    out := new(RequestVoteResponse)
    err := c.cc.Invoke(ctx, "/raftpb.RaftService/RequestVote", in, out, opts...)
    if err != nil {
        return nil, err
    }
    return out, nil
}

// Server API

type RaftServiceServer interface {
    AppendEntries(context.Context, *AppendEntriesRequest) (*AppendEntriesResponse, error)
    RequestVote(context.Context, *RequestVoteRequest) (*RequestVoteResponse, error)
}

type UnimplementedRaftServiceServer struct{}

func (*UnimplementedRaftServiceServer) AppendEntries(context.Context, *AppendEntriesRequest) (*AppendEntriesResponse, error) {
    return nil, grpc.Errorf(grpc.Code(grpc.Unimplemented), "method AppendEntries not implemented")
}
func (*UnimplementedRaftServiceServer) RequestVote(context.Context, *RequestVoteRequest) (*RequestVoteResponse, error) {
    return nil, grpc.Errorf(grpc.Code(grpc.Unimplemented), "method RequestVote not implemented")
}

func RegisterRaftServiceServer(s *grpc.Server, srv RaftServiceServer) {
    s.RegisterService(&_RaftService_serviceDesc, srv)
}

var _RaftService_serviceDesc = grpc.ServiceDesc{
    ServiceName: "raftpb.RaftService",
    HandlerType: (*RaftServiceServer)(nil),
    Methods: []grpc.MethodDesc{
        {
            MethodName: "AppendEntries",
            Handler:    _RaftService_AppendEntries_Handler,
        },
        {
            MethodName: "RequestVote",
            Handler:    _RaftService_RequestVote_Handler,
        },
    },
    Streams:  []grpc.StreamDesc{},
    Metadata: "raft.proto",
}
