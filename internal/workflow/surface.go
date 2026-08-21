package workflow

var WorkflowSurface = []any{NewFixedClock, (*Coordinator).Inspect, (*Coordinator).SubscribeEvents, (*Coordinator).Abort, (*Coordinator).SampleCount, (*Subscription).Close}
