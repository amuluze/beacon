// Package model
// Date: 2024/3/6 11:05
// Author: Amu
// Description:
package model

import "github.com/google/wire"

var Set = wire.NewSet(NewModels)

type Models struct{}

func NewModels() *Models {
	return &Models{}
}

func (a *Models) GetAllModels() []interface{} {
	models := []interface{}{
		new(User),
		new(Role),
		new(Resource),
		new(Audit),
		new(AlarmThreshold),
		new(AlarmMessageSetting),
		new(Mail),
		new(DingTalk),
		new(Feishu),
		new(WeCom),
		new(Agent),
		new(AgentSetting),
		new(EditionBinding),
		new(MonitorHost),
		new(MonitorCPU),
		new(MonitorMemory),
		new(MonitorDisk),
		new(MonitorNet),
		new(MonitorNetConn),
		new(MonitorDocker),
		new(MonitorContainer),
		new(MonitorImage),
		new(MonitorNetwork),
		new(Session),
	}
	return append(models, extraModels()...)
}
