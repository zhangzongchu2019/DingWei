const assert = require('assert');
const {projectionDeadline} = require('./inbox-lag-probe-assertions');

function namedFailure(record, now, expected, oracle) {
  assert.throws(() => projectionDeadline(record, now),
    error => error instanceof assert.AssertionError && error.message === expected,
    oracle);
}

for (const record of [null, undefined]) {
  namedFailure(record, 0, 'HPC_PROJECTION_RECORD_REQUIRED',
    'HPC_PROJECTION_NULL_MUST_FAIL_AT_RECORD_PRECONDITION');
}
for (const deadline of [null, undefined, NaN, Infinity, '10000']) {
  namedFailure({deadline}, 0, 'HPC_PROJECTION_DEADLINE_REQUIRED',
    'HPC_PROJECTION_INVALID_DEADLINE_MUST_FAIL_AT_DEADLINE_PRECONDITION');
}
for (const now of [10000, 10001, NaN, Infinity]) {
  namedFailure({deadline:10000}, now, 'HPC_PROJECTION_SAMPLE_MUST_BE_UNEXPIRED',
    'HPC_PROJECTION_EXPIRED_SAMPLE_MUST_FAIL_AT_FRESHNESS_PRECONDITION');
}
assert.equal(projectionDeadline({deadline:10000}, 9999), 10000,
  'HPC_PROJECTION_FRESH_SAMPLE_PRESERVES_EXACT_DEADLINE');
console.log('PASS projection probe preconditions: null, invalid deadline, exact expiry, fresh sample');
