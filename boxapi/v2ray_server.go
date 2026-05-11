package boxapi

import (
	"context"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
)

type SbV2rayServer struct {
	ss *SbStatsService
}

func NewSbV2rayServer(options option.V2RayStatsServiceOptions) *SbV2rayServer {
	return &SbV2rayServer{
		ss: NewSbStatsService(options),
	}
}

func AttachStatsService(instance *box.Box, stats *SbStatsService) {
	if instance != nil && stats != nil {
		instance.Router().AppendTracker(stats)
	}
}

func (s *SbV2rayServer) Name() string                         { return "neko v2ray server" }
func (s *SbV2rayServer) Start(stage adapter.StartStage) error { return nil }
func (s *SbV2rayServer) Close() error                         { return nil }
func (s *SbV2rayServer) StatsService() adapter.ConnectionTracker {
	if s == nil {
		return nil
	}
	return s.ss
}

// NekoRay style API

func (s *SbV2rayServer) QueryStats(name string) int64 {
	if s == nil || s.ss == nil {
		return 0
	}
	value, err := s.ss.GetStats(context.TODO(), name, true)
	if err == nil {
		return value
	}
	return 0
}
