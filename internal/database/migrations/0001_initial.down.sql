DROP INDEX IF EXISTS audit_events_target_idx;
DROP INDEX IF EXISTS audit_events_actor_idx;
DROP TABLE IF EXISTS audit_events;

DROP INDEX IF EXISTS deployments_node_id_idx;
DROP INDEX IF EXISTS deployments_application_id_idx;
DROP TABLE IF EXISTS deployments;

DROP INDEX IF EXISTS nodes_status_idx;
DROP TABLE IF EXISTS nodes;

DROP INDEX IF EXISTS applications_status_idx;
DROP INDEX IF EXISTS applications_owner_id_idx;
DROP TABLE IF EXISTS applications;

DROP TABLE IF EXISTS users;
