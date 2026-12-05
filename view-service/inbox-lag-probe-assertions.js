// Test-only preconditions for the isolated inbox projection browser probe.
const assert = require('assert');

function projectionDeadline(record, now) {
  assert(record !== null && typeof record === 'object', 'HPC_PROJECTION_RECORD_REQUIRED');
  assert(Number.isFinite(record.deadline), 'HPC_PROJECTION_DEADLINE_REQUIRED');
  assert(Number.isFinite(now) && now < record.deadline, 'HPC_PROJECTION_SAMPLE_MUST_BE_UNEXPIRED');
  return record.deadline;
}

module.exports = {projectionDeadline};
