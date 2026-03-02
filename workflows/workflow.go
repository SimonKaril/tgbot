package workflows

import (
	"fmt"
	"time"

	"git.168tzi.com/cash/tgbot/internal/base"
	"git.168tzi.com/cash/tgbot/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

var (
	svcCtx *svc.ServiceContext
)

func Init(svc *svc.ServiceContext) []worker.Worker {
	svcCtx = svc

	workers := make([]worker.Worker, 0)

	broadcastWorker := worker.New(svc.TemporalCli, BroadcastTgbotMessageWorkflowTaskQueue, worker.Options{})
	workers = append(workers, broadcastWorker)

	broadcastWorker.RegisterWorkflow(BroadcastTgbotMessageWorkflow)
	broadcastWorker.RegisterActivity(BroadcastTgbotMessageActivity)
	broadcastWorker.RegisterActivity(GetTgbotListActivity)
	broadcastWorker.RegisterActivity(GetOperationDataActivity)
	broadcastWorker.RegisterActivity(GetPushExtraListActivity)
	broadcastWorker.RegisterActivity(GetReceiverIDListActivity)
	broadcastWorker.RegisterActivity(BroadcastTgbotMessageWorkflowActivity)
	broadcastWorker.RegisterActivity(GetCompanyInfoActivity)

	return workers
}

func CreateIntervalSchedule(intervalHours int) error {
	scheduleID := GetTgbotPushScheduleID(base.PushCycleHour, "N", int32(intervalHours))
	workflowID := GetTgbotPushWorkflowID(base.PushCycleHour, "N", int32(intervalHours))
	spec := client.ScheduleSpec{
		Intervals: []client.ScheduleIntervalSpec{
			{
				Every: time.Duration(intervalHours) * time.Minute,
			},
		},
	}

	return createOrUpdate(scheduleID, spec, workflowID, base.PushCycleHour, "N", int32(intervalHours))
}

func CreateDailySchedule(hour int, timezone string) error {
	scheduleID := GetTgbotPushScheduleID(base.PushCycleDay, timezone, int32(hour))
	workflowID := GetTgbotPushWorkflowID(base.PushCycleDay, timezone, int32(hour))
	spec := client.ScheduleSpec{
		CronExpressions: []string{
			fmt.Sprintf("0 %d * * *", hour),
		},
		TimeZoneName: timezone,
	}

	return createOrUpdate(scheduleID, spec, workflowID, base.PushCycleDay, timezone, int32(hour))
}

func createOrUpdate(scheduleID string, spec client.ScheduleSpec, workflowID string, pushCycle int32, pushTimeZone string, pushTime int32) error {
	logx.Infof("createOrUpdate scheduleID(%s), spec(%+v), workflowID(%s), pushCycle(%d), pushTimeZone(%s), pushTime(%d)", scheduleID, spec, workflowID, pushCycle, pushTimeZone, pushTime)
	traceId := GetTgbotPushTraceId(pushCycle, pushTimeZone, pushTime)
	traceCtx := GetTraceCtxFromTraceId(traceId)

	scheduleClient := svcCtx.TemporalCli.ScheduleClient()

	action := &client.ScheduleWorkflowAction{
		Workflow:  BroadcastTgbotMessageWorkflow,
		TaskQueue: BroadcastTgbotMessageWorkflowTaskQueue,
		ID:        workflowID,
		Args:      []interface{}{&WorkflowArgs{PushCycle: pushCycle, PushTimeZone: pushTimeZone, PushTime: pushTime}},
	}

	schedule := client.Schedule{
		Spec:   &spec,
		Action: action,
		Policy: &client.SchedulePolicies{
			Overlap: enums.SCHEDULE_OVERLAP_POLICY_SKIP,
		},
	}

	// 1️⃣ 先尝试获取
	handle := scheduleClient.GetHandle(traceCtx, scheduleID)

	currentSchedule, err := handle.Describe(traceCtx)
	if err != nil {
		logx.Errorf("createOrUpdate Describe failed to describe scheduleID(%s), err(%+v)", scheduleID, err)
	}

	if err == nil {
		schedule.State = currentSchedule.Schedule.State
		// 已存在 → 更新
		return handle.Update(traceCtx, client.ScheduleUpdateOptions{
			DoUpdate: func(input client.ScheduleUpdateInput) (*client.ScheduleUpdate, error) {
				return &client.ScheduleUpdate{
					Schedule: &schedule,
				}, nil
			},
		})
	}

	// 2️⃣ 不存在 → 创建
	_, err = scheduleClient.Create(traceCtx, client.ScheduleOptions{
		ID:   scheduleID,
		Spec: spec,
		Action: &client.ScheduleWorkflowAction{
			Workflow:  BroadcastTgbotMessageWorkflow,
			TaskQueue: BroadcastTgbotMessageWorkflowTaskQueue,
			ID:        "",
			Args:      []interface{}{&WorkflowArgs{PushCycle: pushCycle, PushTimeZone: pushTimeZone, PushTime: pushTime}},
		},
		Overlap: enums.SCHEDULE_OVERLAP_POLICY_SKIP,
	})
	if err != nil {
		logx.Errorf("createOrUpdate Create failed to create scheduleID(%s), spec(%+v), workflowID(%s), pushCycle(%d), pushTimeZone(%s), pushTime(%d), err(%+v)", scheduleID, spec, workflowID, pushCycle, pushTimeZone, pushTime, err)
		return err
	}

	return nil
}
