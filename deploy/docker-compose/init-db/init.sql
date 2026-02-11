-- Database initialization for the observability demo project
-- This script runs automatically when PostgreSQL container starts for the first time

CREATE TABLE IF NOT EXISTS tasks (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    completed   BOOLEAN DEFAULT FALSE,
    created_by  VARCHAR(50) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Create index for common queries
CREATE INDEX IF NOT EXISTS idx_tasks_completed ON tasks (completed);
CREATE INDEX IF NOT EXISTS idx_tasks_created_by ON tasks (created_by);

-- Insert seed data for demo
INSERT INTO tasks (title, description, completed, created_by) VALUES
    ('Setup monitoring stack', 'Configure VictoriaMetrics, VictoriaLogs, and VictoriaTraces', false, 'system'),
    ('Deploy FastAPI service', 'Build and deploy the Python FastAPI application', false, 'system'),
    ('Deploy Fiber service', 'Build and deploy the Go Fiber application', false, 'system'),
    ('Configure Grafana dashboards', 'Create overview dashboard with metrics, logs, and traces', false, 'system'),
    ('Run load tests', 'Generate traffic to produce meaningful observability data', false, 'system')
ON CONFLICT DO NOTHING;
