-- 001_initial_schema.sql
-- Up
CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    path TEXT,
    content_hash TEXT,
    status TEXT NOT NULL DEFAULT "pending",
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE relationships (
    id TEXT PRIMARY KEY,
    from_artifact_id TEXT NOT NULL,
    to_artifact_id TEXT NOT NULL,
    relationship_type TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_artifact_id) REFERENCES artifacts(id),
    FOREIGN KEY (to_artifact_id) REFERENCES artifacts(id),
    UNIQUE(from_artifact_id, to_artifact_id, relationship_type)
);

CREATE TABLE validations (
    id TEXT PRIMARY KEY,
    artifact_id TEXT NOT NULL,
    validation_type TEXT NOT NULL,
    status TEXT NOT NULL,
    message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (artifact_id) REFERENCES artifacts(id)
);

CREATE TABLE atomic_tasks (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,
    artifact_id TEXT,
    goal TEXT NOT NULL,
    context_package TEXT,
    acceptance_criteria TEXT,
    agent_tier TEXT NOT NULL,
    model TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT "pending",
    dependencies TEXT,
    placeholders TEXT,
    output_path TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE features (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    prd_section TEXT,
    complexity TEXT,
    status TEXT NOT NULL DEFAULT "pending",
    atomic_task_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE resynthesis_log (
    id TEXT PRIMARY KEY,
    feature_id TEXT NOT NULL,
    task_ids TEXT,
    merge_strategy TEXT,
    conflicts TEXT,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE TABLE visualizations (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    view_mode TEXT NOT NULL,
    format TEXT NOT NULL,
    content TEXT NOT NULL,
    artifact_ids TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE context_packages (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    artifact_ids TEXT,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    max_tokens INTEGER NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (task_id) REFERENCES atomic_tasks(id)
);

CREATE TABLE session_logs (
    id TEXT PRIMARY KEY,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    task_id TEXT,
    agent_id TEXT,
    event TEXT NOT NULL,
    metadata TEXT
);

-- Down
DROP TABLE IF EXISTS session_logs;
DROP TABLE IF EXISTS context_packages;
DROP TABLE IF EXISTS visualizations;
DROP TABLE IF EXISTS resynthesis_log;
DROP TABLE IF EXISTS features;
DROP TABLE IF EXISTS atomic_tasks;
DROP TABLE IF EXISTS validations;
DROP TABLE IF EXISTS relationships;
DROP TABLE IF EXISTS artifacts;

