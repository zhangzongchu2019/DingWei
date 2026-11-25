-- OFFLINE ONLY. Leader/owner approval and stopped Hub required; preserve both
-- databases, all B rows and old receipts before running. Never on a live Hub.
PRAGMA busy_timeout=5000;
PRAGMA synchronous=FULL;
BEGIN IMMEDIATE;
UPDATE external_send_result SET state='unknown',reason='external_result_unknown',updated_ms=CAST(strftime('%s','now') AS INTEGER)*1000 WHERE state IN ('preparing','queued','sending');
UPDATE message SET status=CASE WHEN (SELECT state FROM external_send_result WHERE job_id=message.id)='external_sent' THEN 'done' ELSE 'dead' END,error='external_result_rollback_isolated' WHERE direction='out' AND status IN ('queued','processing') AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=message.id);
COMMIT;
SELECT count(*) AS replayable_B_jobs_must_be_zero FROM message WHERE direction='out' AND status IN ('queued','processing') AND EXISTS(SELECT 1 FROM external_send_result WHERE job_id=message.id);
