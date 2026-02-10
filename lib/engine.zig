const std = @import("std");

pub const MetricEvent = extern struct { value: f64, timestamp: i64 };

pub const AggregateResult = extern struct {
    min: f64,
    max: f64,
    avg: f64,
    p95: f64,
    p99: f64,
    count: i32,
};

fn compareEvents(_: void, lhs: MetricEvent, rhs: MetricEvent) bool {
    return lhs.value < rhs.value;
}

export fn calculate_stats(events_ptr: [*]MetricEvent, count: i32) AggregateResult {
    if (count <= 0) return AggregateResult{ .min = 0, .max = 0, .avg = 0, .p95 = 0, .p99 = 0, .count = 0 };

    const events = events_ptr[0..@intCast(count)];

    var sum: f64 = 0;
    for (events) |event| {
        sum += event.value;
    }

    std.mem.sort(MetricEvent, events, {}, compareEvents);

    const idx_p95: usize = @intFromFloat(@as(f64, @floatFromInt(count)) * 0.95);
    const idx_p99: usize = @intFromFloat(@as(f64, @floatFromInt(count)) * 0.99);

    return AggregateResult{
        .min = events[0].value,
        .max = events[events.len - 1].value,
        .avg = sum / @as(f64, @floatFromInt(count)),
        .p95 = events[idx_p95].value,
        .p99 = events[idx_p99].value,
        .count = count,
    };
}
