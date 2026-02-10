package scheduler

import (
	"github.com/drama-generator/backend/application/services"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type ResourceTransferScheduler struct {
	cron            *cron.Cron
	transferService *services.ResourceTransferService
	db              *gorm.DB
	log             *logger.Logger
	running         bool
}

func NewResourceTransferScheduler(
	transferService *services.ResourceTransferService,
	db *gorm.DB,
	log *logger.Logger,
) *ResourceTransferScheduler {
	return &ResourceTransferScheduler{
		cron:            cron.New(cron.WithSeconds()),
		transferService: transferService,
		db:              db,
		log:             log,
		running:         false,
	}
}

// Start 启动定时任务
// 注意: MinIO 转存功能已从 ResourceTransferService 中移除，
// 调度器保留结构以备后续恢复，但当前不执行任何转存操作。
func (s *ResourceTransferScheduler) Start() error {
	if s.running {
		s.log.Warn("Resource transfer scheduler already running")
		return nil
	}

	s.log.Info("Resource transfer scheduler initialized (no-op: MinIO transfer removed)")
	s.running = true
	return nil
}

// Stop 停止定时任务
func (s *ResourceTransferScheduler) Stop() {
	if !s.running {
		return
	}

	s.log.Info("Stopping resource transfer scheduler...")
	ctx := s.cron.Stop()
	<-ctx.Done()
	s.running = false
	s.log.Info("Resource transfer scheduler stopped")
}

// RunNow 立即执行一次转存任务（用于手动触发）
// 当前为空操作，MinIO 转存功能已移除
func (s *ResourceTransferScheduler) RunNow() {
	s.log.Info("Resource transfer skipped: MinIO transfer not configured")
}

// RunFullScan 立即执行一次全量扫描（用于手动触发）
// 当前为空操作，MinIO 转存功能已移除
func (s *ResourceTransferScheduler) RunFullScan() {
	s.log.Info("Full resource scan skipped: MinIO transfer not configured")
}
