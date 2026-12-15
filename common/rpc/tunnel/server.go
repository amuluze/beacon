// Package tunnel implements the reverse tunnel transport layer.
// Server accepts Agent connections and dispatches RPC frames.
package tunnel

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
)

// AgentInfo carries metadata about a connected agent.
type AgentInfo struct {
	AgentID string
	Version string
	OS      string
	Arch    string
}

// RegistrationPayload is the JSON payload sent by an agent during registration.
type RegistrationPayload struct {
	AgentID   string `json:"agent_id"`
	Version   string `json:"version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	JoinToken string `json:"join_token"`
	// Role selects the stream role: "control" (default, legacy behaviour) or
	// "data" (a push-only channel on the same connection used for monitoring
	// batches). An empty value means control for backward compatibility.
	Role string `json:"role,omitempty"`
}

// Stream roles carried in RegistrationPayload.Role.
const (
	// RoleControl is the default stream role: the Server dispatches RPC calls
	// over it and the agent is registered in the online registry.
	RoleControl = "control"
	// RoleData is a push-only stream on the same connection. It is
	// authenticated like a control stream but never registers the agent in
	// the online registry.
	RoleData = "data"
)

// DataHandler processes a payload pushed by an Agent over a data stream.
// The handler returns an error to reject that payload; the stream stays open.
type DataHandler func(ctx context.Context, agentID string, method string, payload []byte) error

// AgentLifecycle is called when an agent connects or disconnects.
type AgentLifecycle interface {
	OnAgentConnect(info AgentInfo)
	OnAgentDisconnect(agentID string)
	OnAgentHeartbeat(agentID string)
}

// pendingCall represents an in-flight RPC call waiting for a response.
// agentID is the target agent: only frames received on that agent's control
// stream may complete the call.
type pendingCall struct {
	agentID   string
	replyChan chan *Frame
}

// pendingStream represents an in-flight streaming RPC.
// agentID is the target agent: only frames received on that agent's control
// stream may deliver chunks or end the stream.
type pendingStream struct {
	agentID   string
	chunkChan chan *Frame
	dropped   atomic.Int64
}

// ServerTunnel is the Server-side tunnel manager.
// It accepts Agent connections and provides a Call interface for dispatching RPCs.
type ServerTunnel struct {
	UnimplementedReverseTunnelServer
	grpcServer     *grpc.Server
	listener       net.Listener
	unixSocketPath string
	agents         sync.Map // map[string]*agentStream
	pending        sync.Map // map[string]*pendingCall   (call_id -> pendingCall)
	streams        sync.Map // map[string]*pendingStream (stream_id -> pendingStream)
	callID         atomic.Uint64
	lifecycle      AgentLifecycle
	joinToken      string
	allowAnonymous bool
	tokenValidator func(agentID, token string) bool
	admission      func(agentID string, tcp bool) error
	tlsConfig      *tls.Config
	dataHandler    DataHandler
}

type agentStream struct {
	agentID string
	sendMu  sync.Mutex
	send    func(*Frame) error
}

// frameSender 抽象底层流写入，便于没有真实 gRPC 流时测试串行化语义。
type frameSender interface {
	Send(*Frame) error
}

// bindSend 绑定串行化的帧写入：gRPC 不允许同一条流上并发 SendMsg，
// 每一帧写入都由 sendMu 保护。
func (as *agentStream) bindSend(sender frameSender) {
	as.send = func(f *Frame) error {
		as.sendMu.Lock()
		defer as.sendMu.Unlock()
		return sender.Send(f)
	}
}

// ServerOption configures the ServerTunnel.
type ServerOption func(*ServerTunnel)

// WithJoinToken sets the join token for agent registration authentication.
func WithJoinToken(token string) ServerOption {
	return func(s *ServerTunnel) {
		s.joinToken = token
	}
}

// WithAgentLifecycle sets the lifecycle callback handler.
func WithAgentLifecycle(l AgentLifecycle) ServerOption {
	return func(s *ServerTunnel) {
		s.lifecycle = l
	}
}

// NewServerTunnel creates a new Server-side tunnel manager.
func NewServerTunnel(opts ...ServerOption) *ServerTunnel {
	s := &ServerTunnel{}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// SetJoinToken configures the optional registration token required from Agents.
func (s *ServerTunnel) SetJoinToken(token string) {
	s.joinToken = token
}

// SetTokenValidator registers an optional per-Agent token verifier.
// It is consulted after the static join token is rejected, so existing
// deployments keep working while new installs can use node-scoped tokens.
func (s *ServerTunnel) SetTokenValidator(validator func(agentID, token string) bool) {
	s.tokenValidator = validator
}

// SetAdmissionValidator registers an optional edition-level admission check.
// It runs after join-token authentication and before the Agent is registered
// in the online registry. Data streams are not re-admitted: they share the
// control stream's authenticated identity.
func (s *ServerTunnel) SetAdmissionValidator(validator func(agentID string, tcp bool) error) {
	s.admission = validator
}

// SetAllowAnonymous explicitly permits Agent registration without a join token.
// By default an empty join token rejects all registrations; callers that
// intentionally run without authentication (e.g. local development) must opt in.
func (s *ServerTunnel) SetAllowAnonymous(allow bool) {
	s.allowAnonymous = allow
}

// SetTLSConfig configures optional TLS credentials for the gRPC server.
func (s *ServerTunnel) SetTLSConfig(cfg *tls.Config) {
	s.tlsConfig = cfg
}

// SetAgentLifecycle registers lifecycle callbacks for agent connect/disconnect.
func (s *ServerTunnel) SetAgentLifecycle(l AgentLifecycle) {
	s.lifecycle = l
}

// Start starts the gRPC server on the given address. Addresses with the
// unix:// prefix are served over a Unix domain socket with owner-only
// permissions, which lets single-host deployments avoid publishing a TCP port.
func (s *ServerTunnel) Start(addr string) error {
	lis, unixPath, err := listenControl(addr)
	if err != nil {
		return err
	}
	s.listener = lis
	s.unixSocketPath = unixPath

	var opts []grpc.ServerOption
	if s.tlsConfig != nil {
		opts = append(opts, grpc.Creds(credentials.NewTLS(s.tlsConfig)))
	}
	// keepalive：MaxConnectionIdle/MaxConnectionAge 兜底回收僵尸与超龄 agent 连接，
	// 避免半开 TCP 长期占用 server 侧读写缓冲。agent 端已有重连循环，周期性重连无副作用。
	opts = append(opts, grpc.KeepaliveParams(keepalive.ServerParameters{
		MaxConnectionIdle:     5 * time.Minute,
		MaxConnectionAge:      30 * time.Minute,
		MaxConnectionAgeGrace: time.Minute,
		Time:                  30 * time.Second,
		Timeout:               10 * time.Second,
	}))
	s.grpcServer = grpc.NewServer(opts...)
	RegisterReverseTunnelServer(s.grpcServer, s)
	slog.Info("server tunnel: listening", "addr", addr)
	return s.grpcServer.Serve(lis)
}

// unixSocketPath 解析 unix:// 控制通道目标；非 unix 目标返回空字符串。
func unixSocketPath(addr string) string {
	const prefix = "unix://"
	if !strings.HasPrefix(addr, prefix) {
		return ""
	}
	return strings.TrimPrefix(addr, prefix)
}

// listenControl 在 TCP 地址或 Unix Socket 路径上监听。Unix 模式下创建
// owner-only 目录与 socket（0700/0600）并清理上次进程残留的 socket 文件。
func listenControl(addr string) (net.Listener, string, error) {
	path := unixSocketPath(addr)
	if path == "" {
		lis, err := net.Listen("tcp", addr)
		return lis, "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, "", fmt.Errorf("create unix socket dir: %w", err)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, "", fmt.Errorf("remove stale unix socket: %w", err)
	}
	lis, err := net.Listen("unix", path)
	if err != nil {
		return nil, "", err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = lis.Close()
		return nil, "", fmt.Errorf("chmod unix socket: %w", err)
	}
	return lis, path, nil
}

// Stop stops the gRPC server and removes the Unix socket file when applicable.
func (s *ServerTunnel) Stop() {
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}
	s.removeUnixSocket()
}

// StopNow 立即关闭 gRPC 监听与所有流，用于进程关停路径。
// 与 Stop 不同，它不等待终端/日志长连接自然结束。
func (s *ServerTunnel) StopNow() {
	if s.grpcServer != nil {
		s.grpcServer.Stop()
	}
	s.removeUnixSocket()
}

func (s *ServerTunnel) removeUnixSocket() {
	if s.unixSocketPath == "" {
		return
	}
	if err := os.Remove(s.unixSocketPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Warn("server tunnel: remove unix socket failed", "path", s.unixSocketPath, "err", err)
	}
}

// takePendingCall atomically removes and returns the pending call for id only
// when it belongs to agentID. A frame from any other agent leaves the entry in
// place, so the real target can still answer.
func (s *ServerTunnel) takePendingCall(id, agentID string) (*pendingCall, bool) {
	v, ok := s.pending.Load(id)
	if !ok {
		return nil, false
	}
	pc, ok := v.(*pendingCall)
	if !ok || pc.agentID != agentID {
		return nil, false
	}
	if !s.pending.CompareAndDelete(id, v) {
		return nil, false
	}
	return pc, true
}

// takePendingStream is the streaming counterpart of takePendingCall: the entry
// is removed only when it belongs to agentID.
func (s *ServerTunnel) takePendingStream(id, agentID string) (*pendingStream, bool) {
	v, ok := s.streams.Load(id)
	if !ok {
		return nil, false
	}
	ps, ok := v.(*pendingStream)
	if !ok || ps.agentID != agentID {
		return nil, false
	}
	if !s.streams.CompareAndDelete(id, v) {
		return nil, false
	}
	return ps, true
}

// Tunnel implements the ReverseTunnelServer interface.
func (s *ServerTunnel) Tunnel(stream grpc.BidiStreamingServer[Frame, Frame]) error {
	// Wait for the first frame — must be REGISTER
	frame, err := stream.Recv()
	if err != nil {
		return err
	}

	if frame.FrameType != FrameType_FRAME_REGISTER {
		slog.Warn("server tunnel: first frame is not REGISTER")
		return nil
	}

	agentID := frame.Method
	if agentID == "" {
		err := &InvalidAgentIDError{}
		slog.Warn("server tunnel: empty agent id rejected")
		return err
	}
	// Parse registration payload for agent metadata.
	info := AgentInfo{AgentID: agentID}
	var regPayload RegistrationPayload
	if len(frame.Payload) > 0 {
		if err := json.Unmarshal(frame.Payload, &regPayload); err != nil {
			slog.Warn("server tunnel: invalid registration payload", "agent_id", agentID, "err", err)
			return fmt.Errorf("invalid registration payload: %w", err)
		}
		info.Version = regPayload.Version
		info.OS = regPayload.OS
		info.Arch = regPayload.Arch
		if regPayload.AgentID != "" {
			info.AgentID = regPayload.AgentID
			agentID = regPayload.AgentID
		}
	}

	// Validate join token
	if !s.validJoinToken(agentID, regPayload.JoinToken) {
		err := &AgentUnauthorizedError{AgentID: agentID}
		_ = stream.Send(&Frame{
			FrameType: FrameType_FRAME_REGISTER_REJECTED,
			Error:     "invalid join token",
		})
		slog.Warn("server tunnel: agent registration rejected", "agent_id", agentID)
		return err
	}

	// Data streams share the connection (and therefore the node certificate
	// identity) with the control stream, but must not register the agent in
	// the online registry: that would shadow the control session and emit
	// spurious connect/disconnect lifecycle events.
	if regPayload.Role == RoleData {
		slog.Info("server tunnel: data stream registered", "agent_id", agentID)
		return s.serveDataStream(stream, agentID)
	}

	if s.admission != nil {
		if err := s.admission(agentID, s.unixSocketPath == ""); err != nil {
			_ = stream.Send(&Frame{
				FrameType: FrameType_FRAME_REGISTER_REJECTED,
				Error:     "agent admission rejected: " + err.Error(),
			})
			slog.Warn("server tunnel: agent admission rejected", "agent_id", agentID, "err", err)
			return &AgentAdmissionError{AgentID: agentID, Err: err}
		}
	}

	as := &agentStream{agentID: agentID}
	as.bindSend(stream)
	if _, loaded := s.agents.LoadOrStore(agentID, as); loaded {
		err := &DuplicateAgentError{AgentID: agentID}
		slog.Warn("server tunnel: duplicate agent rejected", "agent_id", agentID)
		return err
	}
	slog.Info("server tunnel: agent registered", "agent_id", agentID)
	defer func() {
		s.agents.Delete(agentID)
		if s.lifecycle != nil {
			s.lifecycle.OnAgentDisconnect(agentID)
		}
		slog.Info("server tunnel: agent disconnected", "agent_id", agentID)
	}()

	if s.lifecycle != nil {
		s.lifecycle.OnAgentConnect(info)
	}

	for {
		frame, err := stream.Recv()
		if err != nil {
			return err
		}

		switch frame.FrameType {
		case FrameType_FRAME_HEARTBEAT:
			if s.lifecycle != nil {
				s.lifecycle.OnAgentHeartbeat(agentID)
			}

		case FrameType_FRAME_REPLY:
			// Route single response to the waiting caller of this agent only.
			// A frame from another agent must not complete (or evict) the call.
			if pc, ok := s.takePendingCall(frame.Id, agentID); ok {
				pc.replyChan <- frame
			}

		case FrameType_FRAME_STREAM_END:
			// Route stream end to the waiting stream consumer of this agent only.
			if ps, ok := s.takePendingStream(frame.Id, agentID); ok {
				if n := ps.dropped.Load(); n > 0 {
					// 流结束前透传丢帧计数，让消费方感知输出不完整。
					frame.Error = fmt.Sprintf("dropped %d chunks (consumer too slow)", n)
					slog.Warn("server tunnel: stream ended with dropped chunks", "stream_id", frame.Id, "dropped", n)
				}
				select {
				case ps.chunkChan <- frame:
				default:
				}
			}

		case FrameType_FRAME_STREAM_DATA:
			// Route streaming chunk only when it comes from the target agent.
			if v, ok := s.streams.Load(frame.Id); ok {
				ps := v.(*pendingStream)
				if ps.agentID == agentID {
					select {
					case ps.chunkChan <- frame:
					default:
						// chunkChan 满（64 帧未消费）：调用方停止读取或 agent 突发洪流。
						// 丢弃避免阻塞 agent 接收循环，并计数以便在流结束时透传给消费方。
						ps.dropped.Add(1)
						slog.Warn("server tunnel: stream chunk dropped (consumer too slow)", "stream_id", frame.Id)
					}
					if frame.Eos {
						s.streams.CompareAndDelete(frame.Id, v)
					}
				}
			}

		default:
			// Legacy behavior: treat as reply, still bound to the target agent.
			if pc, ok := s.takePendingCall(frame.Id, agentID); ok {
				pc.replyChan <- frame
			}
		}
	}
}

// serveDataStream consumes a data stream: the Agent pushes payloads and the
// Server hands them to the data handler. The stream is authenticated by the
// registration handshake (join token plus the connection-level client
// certificate) and never touches the agent online registry.
//
// A rejected payload only drops that payload: the stream stays open and the
// agent may continue pushing.
func (s *ServerTunnel) serveDataStream(stream grpc.BidiStreamingServer[Frame, Frame], agentID string) error {
	for {
		frame, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			slog.Debug("server tunnel: data stream ended", "agent_id", agentID, "err", err)
			return nil
		}

		switch frame.FrameType {
		case FrameType_FRAME_STREAM_DATA:
			if s.dataHandler == nil {
				slog.Warn("server tunnel: data payload dropped (no handler)", "agent_id", agentID)
				continue
			}
			if err := s.dataHandler(context.Background(), agentID, frame.Method, frame.Payload); err != nil {
				slog.Error("server tunnel: data payload rejected", "agent_id", agentID, "method", frame.Method, "error", err)
				_ = stream.Send(&Frame{
					FrameType: FrameType_FRAME_REPLY,
					Id:        frame.Id,
					Error:     err.Error(),
				})
				continue
			}
			_ = stream.Send(&Frame{
				FrameType: FrameType_FRAME_REPLY,
				Id:        frame.Id,
			})

		case FrameType_FRAME_HEARTBEAT:
			// Keep-alive on the data stream; liveness is tracked by the control stream.
		default:
			slog.Debug("server tunnel: unexpected frame on data stream", "agent_id", agentID, "frame_type", frame.FrameType)
		}
	}
}

// SetDataHandler registers the handler for payloads pushed over data streams.
func (s *ServerTunnel) SetDataHandler(h DataHandler) {
	s.dataHandler = h
}

func (s *ServerTunnel) validJoinToken(agentID, token string) bool {
	if s.joinToken == "" {
		return s.allowAnonymous
	}
	if len(token) == len(s.joinToken) && subtle.ConstantTimeCompare([]byte(token), []byte(s.joinToken)) == 1 {
		return true
	}
	if s.tokenValidator != nil {
		return s.tokenValidator(agentID, token)
	}
	return false
}

// Call dispatches an RPC call to an agent and waits for the response.
func (s *ServerTunnel) Call(ctx context.Context, agentID string, method string, args interface{}, reply interface{}) error {
	payload, err := marshalArgs(args)
	if err != nil {
		return err
	}

	id := s.nextID()
	frame := &Frame{
		Id:        id,
		Method:    method,
		Payload:   payload,
		FrameType: FrameType_FRAME_REQUEST,
	}

	as, ok := s.agents.Load(agentID)
	if !ok {
		return &AgentOfflineError{AgentID: agentID}
	}

	pc := &pendingCall{agentID: agentID, replyChan: make(chan *Frame, 1)}
	s.pending.Store(id, pc)
	defer s.pending.Delete(id)

	if err := as.(*agentStream).send(frame); err != nil {
		return err
	}

	select {
	case resp := <-pc.replyChan:
		if resp.Error != "" {
			return &RPCError{Method: method, Err: resp.Error}
		}
		return unmarshalReply(resp.Payload, reply)
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StreamCall sends an RPC call and returns a channel to receive streaming chunks.
func (s *ServerTunnel) StreamCall(ctx context.Context, agentID string, method string, args interface{}) (<-chan *Frame, error) {
	payload, err := marshalArgs(args)
	if err != nil {
		return nil, err
	}

	id := s.nextID()
	frame := &Frame{
		Id:        id,
		Method:    method,
		Payload:   payload,
		FrameType: FrameType_FRAME_REQUEST,
	}

	as, ok := s.agents.Load(agentID)
	if !ok {
		return nil, &AgentOfflineError{AgentID: agentID}
	}

	ps := &pendingStream{agentID: agentID, chunkChan: make(chan *Frame, 64)}
	s.streams.Store(id, ps)
	// Clean up stream entry when context is cancelled
	go func() {
		<-ctx.Done()
		s.streams.Delete(id)
	}()

	if err := as.(*agentStream).send(frame); err != nil {
		s.streams.Delete(id)
		return nil, err
	}

	return ps.chunkChan, nil
}

// AgentIDs returns the list of connected agent IDs.
func (s *ServerTunnel) AgentIDs() []string {
	var ids []string
	s.agents.Range(func(key, _ interface{}) bool {
		ids = append(ids, key.(string))
		return true
	})
	return ids
}

// IsOnline checks if an agent is currently connected.
func (s *ServerTunnel) IsOnline(agentID string) bool {
	_, ok := s.agents.Load(agentID)
	return ok
}

// AgentInfo returns info about all connected agents.
func (s *ServerTunnel) AgentCount() int {
	count := 0
	s.agents.Range(func(_, _ interface{}) bool {
		count++
		return true
	})
	return count
}

func (s *ServerTunnel) nextID() string {
	return "rpc-" + strconv.FormatUint(s.callID.Add(1), 10)
}

// AgentOfflineError is returned when the target agent is not connected.
type AgentOfflineError struct {
	AgentID string
}

func (e *AgentOfflineError) Error() string {
	return "agent " + e.AgentID + " is offline"
}

// InvalidAgentIDError is returned when an Agent registers without an identity.
type InvalidAgentIDError struct{}

func (e *InvalidAgentIDError) Error() string {
	return "agent id is required"
}

// AgentUnauthorizedError is returned when an Agent registration token is invalid.
type AgentUnauthorizedError struct {
	AgentID string
}

func (e *AgentUnauthorizedError) Error() string {
	return "agent " + e.AgentID + " is unauthorized"
}

// AgentAdmissionError is returned when the edition admission policy rejects a
// registration that otherwise passed join-token authentication.
type AgentAdmissionError struct {
	AgentID string
	Err     error
}

func (e *AgentAdmissionError) Error() string {
	return "agent " + e.AgentID + " admission rejected: " + e.Err.Error()
}

func (e *AgentAdmissionError) Unwrap() error {
	return e.Err
}

// DuplicateAgentError is returned when an Agent ID is already connected.
type DuplicateAgentError struct {
	AgentID string
}

func (e *DuplicateAgentError) Error() string {
	return "agent " + e.AgentID + " is already connected"
}

// RPCError is returned when the agent returns an RPC error.
type RPCError struct {
	Method string
	Err    string
}

func (e *RPCError) Error() string {
	return "rpc " + e.Method + " failed: " + e.Err
}
