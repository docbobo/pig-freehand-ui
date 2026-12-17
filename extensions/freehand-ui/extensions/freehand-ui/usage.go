package freehandui

// The footer needs two numbers: how full the context is and what the session
// has cost. PiG reports the first through GetContextUsage; the second it
// leaves to the model's price list and the usage on each message. A harness
// that tracks a different context publishes its own figures on HUDChannel and
// these defaults step aside.

import (
	sdk "github.com/Pi-in-Go/PiG/extensions/sdk"
)

// setSessionCost prices the branch the thread just replayed.
func (u *uiState) setSessionCost(ctx sdk.Context) {
	info, err := ctx.GetModelInfo()
	if err != nil || info == nil {
		return
	}
	branch, err := ctx.GetBranch()
	if err != nil {
		return
	}
	var total float64
	for _, entry := range branch {
		if entry.Role == "assistant" && entry.Usage != nil {
			total += priceUsage(info, usageMap(entry.Usage))
		}
	}
	u.mu.Lock()
	if !u.hudCost {
		u.cost = total
	}
	u.mu.Unlock()
}

// addUsageCost adds one live message's price to the running total.
func (u *uiState) addUsageCost(ctx sdk.Context, usage map[string]any) {
	if len(usage) == 0 {
		return
	}
	info, err := ctx.GetModelInfo()
	if err != nil || info == nil {
		return
	}
	price := priceUsage(info, usage)
	u.mu.Lock()
	if !u.hudCost {
		u.cost += price
	}
	u.mu.Unlock()
}

// usageMap is a session usage object in the generic shape priceUsage reads.
func usageMap(usage *sdk.UsageInfo) map[string]any {
	if usage == nil {
		return nil
	}
	return map[string]any{
		"input":      float64(usage.Input),
		"output":     float64(usage.Output),
		"cacheRead":  float64(usage.CacheRead),
		"cacheWrite": float64(usage.CacheWrite),
	}
}

// priceUsage multiplies a usage object by the active model's per-million
// rates. An unknown field is zero, as pi-ai's calculateCost treats it.
func priceUsage(info *sdk.ModelInfo, usage map[string]any) float64 {
	if info == nil {
		return 0
	}
	perMillion := func(name string) float64 {
		number, _ := numberValue(usage[name])
		return number / 1e6
	}
	return perMillion("input")*info.InputCostPer1M +
		perMillion("output")*info.OutputCostPer1M +
		perMillion("cacheRead")*info.CacheReadCostPer1M +
		perMillion("cacheWrite")*info.CacheWriteCostPer1M
}

// usageFromMessage reads the usage object off a message_end payload.
func usageFromMessage(value any) map[string]any {
	message := mapValue(value)
	if message == nil {
		return nil
	}
	return mapValue(message["usage"])
}
