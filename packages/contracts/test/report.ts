// Checks on a report that JSON Schema cannot express. Keep equivalent to report_test.go.
interface Report {
  payload: {
    executionId: string;
    executionSnapshot: { executionId: string; steps: { stepExecutionId: string; stepId: string }[] };
    sourceEvents: { eventId: string; executionSequence: number; stepExecutionId?: string }[];
  };
}

/** Expects a document that already matches the schema. */
export function reportErrors(document: unknown): Set<string> {
  const { payload } = document as Report;
  const { executionId, steps } = payload.executionSnapshot;
  const events = payload.sourceEvents;
  const ids = new Set<string>();
  if (executionId !== payload.executionId) ids.add("binding@/payload/executionSnapshot/executionId");
  const known = new Set(steps.map((s) => s.stepExecutionId));
  if (known.size < steps.length || new Set(steps.map((s) => s.stepId)).size < steps.length) ids.add("unique@/payload/executionSnapshot/steps");
  if (new Set(events.map((e) => e.eventId)).size < events.length) ids.add("unique@/payload/sourceEvents");
  events.forEach((e, i) => {
    const before = events[i - 1];
    if (before && e.executionSequence !== before.executionSequence + 1) ids.add("sequence@/payload/sourceEvents");
    if (e.stepExecutionId !== undefined && !known.has(e.stepExecutionId)) ids.add(`binding@/payload/sourceEvents/${i}/stepExecutionId`);
  });
  return ids;
}
