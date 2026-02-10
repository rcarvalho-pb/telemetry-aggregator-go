#ifndef TELEMETRY_H
#define TELEMETRY_H


typedef struct {
  double value;
  long long timestamp;
} MetricEvent;

typedef struct {
  double min;
  double max;
  double avg;
  double p95;
  double p99;
  int count;
} AggregateResult;

AggregateResult calculate_stats(const MetricEvent* events, int count);

#endif
