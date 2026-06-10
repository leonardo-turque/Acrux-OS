package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func EnsureSchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	statements := []string{
		`CREATE EXTENSION IF NOT EXISTS pgcrypto`,
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			full_name TEXT NOT NULL,
			cpf_hash TEXT NOT NULL,
			cpf_last4 CHAR(4) NOT NULL,
			cpf_normalized TEXT,
			cpf_display TEXT,
			birth_date DATE NOT NULL,
			phone TEXT NOT NULL DEFAULT '',
			phone_normalized TEXT,
			phone_display TEXT,
			email TEXT NOT NULL,
			email_verified_at TIMESTAMPTZ,
			area TEXT,
			status TEXT NOT NULL DEFAULT 'approved',
			role TEXT NOT NULL DEFAULT 'member',
			blocked_until TIMESTAMPTZ,
			disabled_at TIMESTAMPTZ,
			deleted_at TIMESTAMPTZ,
			face_enrolled BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key`,
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS users_cpf_hash_key`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS phone TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS cpf_normalized TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS cpf_display TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_normalized TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_display TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS area TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'member'`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS blocked_until TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS face_enrolled BOOLEAN NOT NULL DEFAULT FALSE`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`UPDATE users SET area='gestao' WHERE area='gestores'`,
		`UPDATE users SET area='social_media' WHERE area='social_midia'`,
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS users_status_check`,
		`ALTER TABLE users ADD CONSTRAINT users_status_check CHECK (status IN ('approved', 'active', 'inactive', 'blocked', 'disabled'))`,
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check`,
		`ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('admin', 'manager', 'member'))`,
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS users_area_check`,
		`ALTER TABLE users ADD CONSTRAINT users_area_check CHECK (area IS NULL OR area IN ('programacao', 'projetos', 'engenharia', 'gestao', 'social_media', 'prototipagem_3d'))`,
		`CREATE TABLE IF NOT EXISTS user_credentials (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE user_credentials ADD COLUMN IF NOT EXISTS id UUID DEFAULT gen_random_uuid()`,
		`ALTER TABLE user_credentials ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`CREATE TABLE IF NOT EXISTS password_credentials (
			user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS user_sessions (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			refresh_token_hash TEXT NOT NULL,
			token_hash TEXT,
			user_agent TEXT NOT NULL DEFAULT '',
			ip_address TEXT NOT NULL DEFAULT '',
			expires_at TIMESTAMPTZ NOT NULL,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS token_hash TEXT`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			refresh_token_hash TEXT NOT NULL,
			user_agent TEXT NOT NULL DEFAULT '',
			ip_address TEXT NOT NULL DEFAULT '',
			expires_at TIMESTAMPTZ NOT NULL,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS user_face_templates (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			registration_request_id UUID,
			model TEXT NOT NULL,
			detector_backend TEXT NOT NULL,
			distance_metric TEXT NOT NULL,
			embedding JSONB NOT NULL,
			active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ NULL
		)`,
		`ALTER TABLE user_face_templates ALTER COLUMN user_id DROP NOT NULL`,
		`ALTER TABLE user_face_templates ADD COLUMN IF NOT EXISTS registration_request_id UUID`,
		`ALTER TABLE user_face_templates ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT TRUE`,
		`CREATE TABLE IF NOT EXISTS registration_requests (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			registration_token_hash TEXT NOT NULL UNIQUE,
			full_name TEXT NOT NULL,
			cpf_hash TEXT NOT NULL,
			cpf_last4 CHAR(4) NOT NULL,
			cpf_normalized TEXT,
			cpf_display TEXT,
			birth_date DATE NOT NULL,
			phone TEXT NOT NULL,
			phone_normalized TEXT,
			phone_display TEXT,
			responsible_full_name TEXT NOT NULL DEFAULT '',
			responsible_email TEXT NOT NULL DEFAULT '',
			responsible_cpf TEXT NOT NULL DEFAULT '',
			responsible_phone TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			face_template_id UUID,
			status TEXT NOT NULL DEFAULT 'pending_email_verification',
			email_verified_at TIMESTAMPTZ,
			face_enrolled BOOLEAN NOT NULL DEFAULT FALSE,
			face_model TEXT,
			face_detector_backend TEXT,
			face_distance_metric TEXT,
			face_embedding JSONB,
			rejection_reason TEXT,
			rejected_reason TEXT,
			approved_by_admin_id TEXT,
			rejected_by_admin_id TEXT,
			approved_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			approved_area TEXT,
			approved_at TIMESTAMPTZ,
			rejected_at TIMESTAMPTZ,
			reviewed_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS registration_token_hash TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS cpf_normalized TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS cpf_display TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS phone TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS phone_normalized TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS phone_display TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS responsible_full_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS responsible_email TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS responsible_cpf TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS responsible_phone TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_template_id UUID`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_enrolled BOOLEAN NOT NULL DEFAULT FALSE`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_model TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_detector_backend TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_distance_metric TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS face_embedding JSONB`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS rejection_reason TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS rejected_reason TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS approved_by_admin_id TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS rejected_by_admin_id TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS approved_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS approved_area TEXT`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS rejected_at TIMESTAMPTZ`,
		`ALTER TABLE registration_requests ADD COLUMN IF NOT EXISTS reviewed_at TIMESTAMPTZ`,
		`UPDATE registration_requests SET approved_area='gestao' WHERE approved_area='gestores'`,
		`UPDATE registration_requests SET approved_area='social_media' WHERE approved_area='social_midia'`,
		`ALTER TABLE registration_requests DROP CONSTRAINT IF EXISTS registration_requests_status_check`,
		`ALTER TABLE registration_requests ADD CONSTRAINT registration_requests_status_check CHECK (status IN ('pending_email_verification', 'pending_admin_approval', 'approved', 'rejected'))`,
		`ALTER TABLE registration_requests DROP CONSTRAINT IF EXISTS registration_requests_approved_area_check`,
		`ALTER TABLE registration_requests ADD CONSTRAINT registration_requests_approved_area_check CHECK (approved_area IS NULL OR approved_area IN ('programacao', 'projetos', 'engenharia', 'gestao', 'social_media', 'prototipagem_3d'))`,
		`CREATE TABLE IF NOT EXISTS email_verification_codes (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			target_type TEXT,
			target_id TEXT,
			registration_request_id UUID REFERENCES registration_requests(id) ON DELETE CASCADE,
			email TEXT NOT NULL,
			code_hash TEXT NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			consumed_at TIMESTAMPTZ,
			attempts INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,

		`ALTER TABLE email_verification_codes ADD COLUMN IF NOT EXISTS target_type TEXT`,
		`ALTER TABLE email_verification_codes ADD COLUMN IF NOT EXISTS target_id TEXT`,
		`ALTER TABLE email_verification_codes ADD COLUMN IF NOT EXISTS user_id UUID REFERENCES users(id) ON DELETE CASCADE`,
		`ALTER TABLE email_verification_codes ADD COLUMN IF NOT EXISTS purpose TEXT NOT NULL DEFAULT 'registration'`,
		`CREATE INDEX IF NOT EXISTS idx_email_codes_user_purpose ON email_verification_codes(user_id, purpose)`,
		`CREATE TABLE IF NOT EXISTS password_reset_codes (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email TEXT NOT NULL,
			code_hash TEXT NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			consumed_at TIMESTAMPTZ,
			attempts INT NOT NULL DEFAULT 0,
			reset_token_hash TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE password_reset_codes ADD COLUMN IF NOT EXISTS reset_token_hash TEXT`,
		`CREATE TABLE IF NOT EXISTS admin_sessions (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL,
			token_hash TEXT,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			revoked_at TIMESTAMPTZ
		)`,
		`ALTER TABLE admin_sessions ADD COLUMN IF NOT EXISTS token_hash TEXT`,
		`ALTER TABLE admin_sessions ADD COLUMN IF NOT EXISTS revoked_at TIMESTAMPTZ`,
		`CREATE TABLE IF NOT EXISTS admin_profiles (
			singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton = TRUE),
			email TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			face_enrolled BOOLEAN NOT NULL DEFAULT FALSE,
			face_model TEXT,
			face_detector_backend TEXT,
			face_distance_metric TEXT,
			face_embedding BYTEA,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			actor_user_id UUID,
			actor_type TEXT NOT NULL DEFAULT 'system',
			actor_id TEXT,
			action TEXT NOT NULL,
			target_type TEXT,
			target_id TEXT,
			entity_type TEXT,
			entity_id TEXT,
			ip_address TEXT,
			user_agent TEXT,
			metadata JSONB,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS actor_user_id UUID`,
		`ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS entity_type TEXT`,
		`ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS entity_id TEXT`,
		`ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS user_agent TEXT`,
		`CREATE TABLE IF NOT EXISTS member_identity_records (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			cpf_hash TEXT NOT NULL UNIQUE,
			cpf TEXT,
			cpf_normalized TEXT,
			full_name TEXT,
			full_name_normalized TEXT NOT NULL,
			birth_date DATE NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS blocked_until TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS disabled_at TIMESTAMPTZ`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ`,
		`CREATE TABLE IF NOT EXISTS team_areas (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE team_areas ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`UPDATE team_areas SET slug='gestao', name='Gestão', updated_at=NOW() WHERE slug='gestores' AND NOT EXISTS (SELECT 1 FROM team_areas WHERE slug='gestao')`,
		`UPDATE team_areas SET slug='social_media', name='Social Media', updated_at=NOW() WHERE slug='social_midia' AND NOT EXISTS (SELECT 1 FROM team_areas WHERE slug='social_media')`,
		`INSERT INTO team_areas (slug, name) VALUES
			('programacao', 'Programação'),
			('projetos', 'Projetos'),
			('engenharia', 'Engenharia'),
			('gestao', 'Gestão'),
			('social_media', 'Social Media'),
			('prototipagem_3d', 'Prototipagem 3D')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`,
		`CREATE TABLE IF NOT EXISTS user_area_assignments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE RESTRICT,
			is_primary BOOLEAN NOT NULL DEFAULT FALSE,
			is_manager BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE user_area_assignments ADD COLUMN IF NOT EXISTS is_primary BOOLEAN NOT NULL DEFAULT FALSE`,
		`UPDATE user_area_assignments ua SET area_id=new_area.id, updated_at=NOW()
			FROM team_areas old_area, team_areas new_area
			WHERE ua.area_id=old_area.id AND old_area.slug='gestores' AND new_area.slug='gestao'`,
		`UPDATE user_area_assignments ua SET area_id=new_area.id, updated_at=NOW()
			FROM team_areas old_area, team_areas new_area
			WHERE ua.area_id=old_area.id AND old_area.slug='social_midia' AND new_area.slug='social_media'`,
		`DELETE FROM team_areas old_area WHERE old_area.slug IN ('gestores', 'social_midia')
			AND NOT EXISTS (SELECT 1 FROM user_area_assignments ua WHERE ua.area_id=old_area.id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_area_assignments_unique_active ON user_area_assignments(user_id, area_id) WHERE deleted_at IS NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_area_assignments_one_primary ON user_area_assignments(user_id) WHERE is_primary = TRUE AND deleted_at IS NULL`,
		`DROP INDEX IF EXISTS idx_user_area_assignments_one_manager_legacy`,
		`CREATE INDEX IF NOT EXISTS idx_user_area_assignments_area ON user_area_assignments(area_id) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_user_area_assignments_manager ON user_area_assignments(area_id, is_manager) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS user_manager_assignments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE RESTRICT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`INSERT INTO user_manager_assignments (user_id, area_id)
			SELECT ua.user_id, ua.area_id
			FROM user_area_assignments ua
			WHERE ua.is_manager = TRUE AND ua.deleted_at IS NULL
			  AND NOT EXISTS (
				SELECT 1
				FROM user_manager_assignments existing
				WHERE existing.user_id = ua.user_id
				  AND existing.deleted_at IS NULL
			  )
			ON CONFLICT DO NOTHING`,
		`DROP INDEX IF EXISTS idx_user_manager_assignments_one_active`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_manager_assignments_unique_active ON user_manager_assignments(user_id, area_id) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_user_manager_assignments_area ON user_manager_assignments(area_id) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS calendar_events (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE RESTRICT,
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			target_type TEXT NOT NULL DEFAULT 'area',
			target_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			starts_at TIMESTAMPTZ NOT NULL,
			ends_at TIMESTAMPTZ,
			location TEXT NOT NULL DEFAULT '',
			meeting_url TEXT,
			status TEXT NOT NULL DEFAULT 'active',
			event_type TEXT NOT NULL CHECK (event_type IN ('team', 'individual', 'mixed')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS target_type TEXT NOT NULL DEFAULT 'area'`,
		`ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS target_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS location TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS meeting_url TEXT`,
		`ALTER TABLE calendar_events ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'`,
		`UPDATE calendar_events SET target_type='member' WHERE event_type='individual' AND target_type='area'`,
		`ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_target_type_check`,
		`ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_target_type_check CHECK (target_type IN ('area', 'member'))`,
		`ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_status_check`,
		`ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_status_check CHECK (status IN ('active', 'cancelled', 'completed'))`,
		`CREATE INDEX IF NOT EXISTS idx_calendar_events_area_starts ON calendar_events(area_id, starts_at) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS calendar_event_assignees (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			event_id UUID NOT NULL REFERENCES calendar_events(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID REFERENCES team_areas(id) ON DELETE SET NULL,
			status TEXT NOT NULL DEFAULT 'invited',
			attendance_source TEXT NOT NULL DEFAULT 'system',
			attendance_entry_id UUID,
			checked_in_at TIMESTAMPTZ,
			checked_out_at TIMESTAMPTZ,
			notes TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(event_id, user_id)
		)`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS area_id UUID REFERENCES team_areas(id) ON DELETE SET NULL`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'invited'`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS attendance_source TEXT NOT NULL DEFAULT 'system'`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS attendance_entry_id UUID`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS checked_in_at TIMESTAMPTZ`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS checked_out_at TIMESTAMPTZ`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS notes TEXT`,
		`ALTER TABLE calendar_event_assignees ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`UPDATE calendar_event_assignees ea SET area_id=e.area_id
			FROM calendar_events e
			WHERE ea.event_id=e.id AND ea.area_id IS NULL`,
		`UPDATE calendar_events e SET target_user_id=ea.user_id
			FROM calendar_event_assignees ea
			WHERE e.id=ea.event_id AND e.target_type='member' AND e.target_user_id IS NULL`,
		`ALTER TABLE calendar_event_assignees DROP CONSTRAINT IF EXISTS calendar_event_assignees_status_check`,
		`ALTER TABLE calendar_event_assignees ADD CONSTRAINT calendar_event_assignees_status_check CHECK (status IN ('invited', 'attended', 'missed', 'excused', 'cancelled'))`,
		`ALTER TABLE calendar_event_assignees DROP CONSTRAINT IF EXISTS calendar_event_assignees_source_check`,
		`ALTER TABLE calendar_event_assignees ADD CONSTRAINT calendar_event_assignees_source_check CHECK (attendance_source IN ('manual', 'system', 'attendance_entry'))`,
		`CREATE INDEX IF NOT EXISTS idx_calendar_event_assignees_user ON calendar_event_assignees(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_calendar_event_assignees_event_status ON calendar_event_assignees(event_id, status)`,
		`CREATE TABLE IF NOT EXISTS area_required_schedules (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE RESTRICT,
			weekday INT NOT NULL CHECK (weekday BETWEEN 0 AND 6),
			start_time TIME NOT NULL,
			end_time TIME,
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_area_required_schedules_area ON area_required_schedules(area_id, weekday) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS member_required_schedules (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE RESTRICT,
			weekday INT NOT NULL CHECK (weekday BETWEEN 0 AND 6),
			start_time TIME NOT NULL,
			end_time TIME,
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_member_required_schedules_user ON member_required_schedules(user_id, weekday) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS attendance_days (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID REFERENCES team_areas(id) ON DELETE SET NULL,
			day DATE NOT NULL,
			required_area BOOLEAN NOT NULL DEFAULT FALSE,
			required_member BOOLEAN NOT NULL DEFAULT FALSE,
			present BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(user_id, area_id, day)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_attendance_days_user_day ON attendance_days(user_id, day)`,
		`CREATE TABLE IF NOT EXISTS work_sessions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID REFERENCES team_areas(id) ON DELETE SET NULL,
			started_at TIMESTAMPTZ NOT NULL,
			ended_at TIMESTAMPTZ,
			start_verified_by_face BOOLEAN NOT NULL DEFAULT FALSE,
			end_verified_by_face BOOLEAN NOT NULL DEFAULT FALSE,
			status TEXT NOT NULL CHECK (status IN ('open', 'completed', 'adjustment_pending', 'adjusted')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_work_sessions_one_open ON work_sessions(user_id) WHERE status = 'open'`,
		`CREATE INDEX IF NOT EXISTS idx_work_sessions_user_started ON work_sessions(user_id, started_at DESC)`,
		`CREATE TABLE IF NOT EXISTS work_session_adjustments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			work_session_id UUID REFERENCES work_sessions(id) ON DELETE CASCADE,
			requested_by_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			area_id UUID REFERENCES team_areas(id) ON DELETE SET NULL,
			requested_start_at TIMESTAMPTZ NOT NULL,
			requested_end_at TIMESTAMPTZ,
			reason TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
			reviewed_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			reviewed_at TIMESTAMPTZ,
			review_note TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_work_session_adjustments_area_status ON work_session_adjustments(area_id, status)`,
		`CREATE TABLE IF NOT EXISTS activity_reports (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			work_session_id UUID NOT NULL REFERENCES work_sessions(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			report_text TEXT NOT NULL,
			category TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(work_session_id)
		)`,
		`ALTER TABLE activity_reports ADD COLUMN IF NOT EXISTS category TEXT`,
		`DELETE FROM activity_reports ar
			USING (
				SELECT id, ROW_NUMBER() OVER (PARTITION BY work_session_id ORDER BY created_at DESC, id DESC) AS rn
				FROM activity_reports
			) ranked
			WHERE ar.id=ranked.id AND ranked.rn > 1`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_activity_reports_work_session_unique ON activity_reports(work_session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_reports_user_created ON activity_reports(user_id, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS work_session_report_links (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			work_session_id UUID NOT NULL REFERENCES work_sessions(id) ON DELETE CASCADE,
			url TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_work_session_report_links_session ON work_session_report_links(work_session_id)`,
		`CREATE TABLE IF NOT EXISTS work_session_attachments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			work_session_id UUID NOT NULL REFERENCES work_sessions(id) ON DELETE CASCADE,
			file_name TEXT NOT NULL,
			mime_type TEXT NOT NULL,
			size BIGINT NOT NULL,
			storage_path TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_work_session_attachments_session ON work_session_attachments(work_session_id)`,
		`CREATE TABLE IF NOT EXISTS area_member_hour_requirements (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			area_id UUID NOT NULL REFERENCES team_areas(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			minimum_hours NUMERIC(8,2) NOT NULL DEFAULT 0,
			period TEXT NOT NULL DEFAULT 'weekly',
			created_by UUID REFERENCES users(id) ON DELETE SET NULL,
			updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		)`,
		`ALTER TABLE area_member_hour_requirements ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ`,
		`ALTER TABLE area_member_hour_requirements DROP CONSTRAINT IF EXISTS area_member_hour_requirements_period_check`,
		`ALTER TABLE area_member_hour_requirements ADD CONSTRAINT area_member_hour_requirements_period_check CHECK (period IN ('weekly'))`,
		`ALTER TABLE area_member_hour_requirements DROP CONSTRAINT IF EXISTS area_member_hour_requirements_minimum_check`,
		`ALTER TABLE area_member_hour_requirements ADD CONSTRAINT area_member_hour_requirements_minimum_check CHECK (minimum_hours >= 0)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_area_member_hour_requirements_active_unique ON area_member_hour_requirements(area_id, user_id, period) WHERE deleted_at IS NULL`,
		`CREATE TABLE IF NOT EXISTS access_blocks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			blocked_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			reason TEXT NOT NULL,
			starts_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			ends_at TIMESTAMPTZ,
			active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			revoked_at TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_access_blocks_user_active ON access_blocks(user_id, active)`,
		`CREATE TABLE IF NOT EXISTS exported_reports (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			requested_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			report_type TEXT NOT NULL,
			format TEXT NOT NULL,
			filters JSONB NOT NULL DEFAULT '{}'::jsonb,
			file_path TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS financial_transactions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			type TEXT NOT NULL,
			amount_cents BIGINT NOT NULL,
			transaction_date DATE NOT NULL,
			category TEXT NOT NULL,
			payment_method TEXT NOT NULL,
			source_type TEXT,
			source_name TEXT,
			destination_type TEXT,
			destination_name TEXT,
			description TEXT NOT NULL,
			notes TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'active',
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			cancelled_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			cancelled_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS amount_cents BIGINT NOT NULL DEFAULT 0`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS transaction_date DATE NOT NULL DEFAULT CURRENT_DATE`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS cancelled_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ`,
		`ALTER TABLE financial_transactions DROP CONSTRAINT IF EXISTS financial_transactions_type_check`,
		`ALTER TABLE financial_transactions ADD CONSTRAINT financial_transactions_type_check CHECK (type IN ('entrada', 'saida'))`,
		`ALTER TABLE financial_transactions DROP CONSTRAINT IF EXISTS financial_transactions_amount_check`,
		`ALTER TABLE financial_transactions ADD CONSTRAINT financial_transactions_amount_check CHECK (amount_cents > 0)`,
		`ALTER TABLE financial_transactions DROP CONSTRAINT IF EXISTS financial_transactions_payment_method_check`,
		`ALTER TABLE financial_transactions ADD CONSTRAINT financial_transactions_payment_method_check CHECK (payment_method IN ('pix', 'dinheiro', 'cartao_credito', 'cartao_debito', 'transferencia_bancaria', 'boleto', 'outro'))`,
		`ALTER TABLE financial_transactions DROP CONSTRAINT IF EXISTS financial_transactions_status_check`,
		`ALTER TABLE financial_transactions ADD CONSTRAINT financial_transactions_status_check CHECK (status IN ('active', 'cancelled'))`,
		`ALTER TABLE financial_transactions DROP CONSTRAINT IF EXISTS financial_transactions_direction_check`,
		`ALTER TABLE financial_transactions ADD CONSTRAINT financial_transactions_direction_check CHECK (
			(type = 'entrada' AND source_type IS NOT NULL AND source_name IS NOT NULL AND destination_type IS NULL AND destination_name IS NULL)
			OR
			(type = 'saida' AND destination_type IS NOT NULL AND destination_name IS NOT NULL AND source_type IS NULL AND source_name IS NULL)
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			sale_price_cents BIGINT NOT NULL,
			cost_price_cents BIGINT NOT NULL DEFAULT 0,
			minimum_sale_quantity INT NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'active',
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS sale_price_cents BIGINT NOT NULL DEFAULT 0`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS cost_price_cents BIGINT NOT NULL DEFAULT 0`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS minimum_sale_quantity INT NOT NULL DEFAULT 1`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE products ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`ALTER TABLE products DROP CONSTRAINT IF EXISTS products_sale_price_check`,
		`ALTER TABLE products ADD CONSTRAINT products_sale_price_check CHECK (sale_price_cents > 0)`,
		`ALTER TABLE products DROP CONSTRAINT IF EXISTS products_cost_price_check`,
		`ALTER TABLE products ADD CONSTRAINT products_cost_price_check CHECK (cost_price_cents >= 0)`,
		`ALTER TABLE products DROP CONSTRAINT IF EXISTS products_minimum_sale_quantity_check`,
		`ALTER TABLE products ADD CONSTRAINT products_minimum_sale_quantity_check CHECK (minimum_sale_quantity > 0)`,
		`ALTER TABLE products DROP CONSTRAINT IF EXISTS products_status_check`,
		`ALTER TABLE products ADD CONSTRAINT products_status_check CHECK (status IN ('active', 'inactive'))`,
		`CREATE TABLE IF NOT EXISTS sales (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
			quantity INT NOT NULL,
			unit_sale_price_cents BIGINT NOT NULL,
			unit_cost_price_cents BIGINT NOT NULL,
			gross_amount_cents BIGINT NOT NULL,
			total_cost_cents BIGINT NOT NULL,
			profit_cents BIGINT NOT NULL,
			payment_method TEXT NOT NULL,
			buyer_name TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			financial_transaction_id UUID REFERENCES financial_transactions(id) ON DELETE SET NULL,
			created_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			cancelled_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			cancelled_at TIMESTAMPTZ,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS buyer_name TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS financial_transaction_id UUID REFERENCES financial_transactions(id) ON DELETE SET NULL`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS updated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS cancelled_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'`,
		`ALTER TABLE sales ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		`ALTER TABLE sales DROP CONSTRAINT IF EXISTS sales_quantity_check`,
		`ALTER TABLE sales ADD CONSTRAINT sales_quantity_check CHECK (quantity > 0)`,
		`ALTER TABLE sales DROP CONSTRAINT IF EXISTS sales_amounts_check`,
		`ALTER TABLE sales ADD CONSTRAINT sales_amounts_check CHECK (unit_sale_price_cents > 0 AND unit_cost_price_cents >= 0 AND gross_amount_cents > 0 AND total_cost_cents >= 0)`,
		`ALTER TABLE sales DROP CONSTRAINT IF EXISTS sales_profit_check`,
		`ALTER TABLE sales ADD CONSTRAINT sales_profit_check CHECK (profit_cents = gross_amount_cents - total_cost_cents)`,
		`ALTER TABLE sales DROP CONSTRAINT IF EXISTS sales_payment_method_check`,
		`ALTER TABLE sales ADD CONSTRAINT sales_payment_method_check CHECK (payment_method IN ('pix', 'dinheiro', 'cartao_credito', 'cartao_debito', 'transferencia_bancaria', 'boleto', 'outro'))`,
		`ALTER TABLE sales DROP CONSTRAINT IF EXISTS sales_status_check`,
		`ALTER TABLE sales ADD CONSTRAINT sales_status_check CHECK (status IN ('active', 'cancelled'))`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_active_unique ON users(email) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_users_cpf_hash ON users(cpf_hash)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_cpf_hash_active_unique ON users(cpf_hash) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_users_status ON users(status)`,
		`CREATE INDEX IF NOT EXISTS idx_users_role ON users(role)`,
		`CREATE INDEX IF NOT EXISTS idx_users_area ON users(area)`,
		`CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id ON user_sessions(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id ON auth_sessions(user_id)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_face_templates_one_active ON user_face_templates(user_id) WHERE user_id IS NOT NULL AND active = TRUE AND deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_registration_requests_email ON registration_requests(email)`,
		`CREATE INDEX IF NOT EXISTS idx_registration_requests_cpf_hash ON registration_requests(cpf_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_registration_requests_status ON registration_requests(status)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_registration_requests_pending_email ON registration_requests(email) WHERE status IN ('pending_email_verification', 'pending_admin_approval')`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_registration_requests_pending_cpf ON registration_requests(cpf_hash) WHERE status IN ('pending_email_verification', 'pending_admin_approval')`,
		`CREATE INDEX IF NOT EXISTS idx_email_codes_request ON email_verification_codes(registration_request_id)`,
		`CREATE INDEX IF NOT EXISTS idx_password_reset_email ON password_reset_codes(email)`,
		`CREATE INDEX IF NOT EXISTS idx_calendar_events_area_id ON calendar_events(area_id) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_calendar_events_starts_at ON calendar_events(starts_at) WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_work_sessions_started_at ON work_sessions(started_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_work_sessions_status ON work_sessions(status)`,
		`CREATE INDEX IF NOT EXISTS idx_exported_reports_requested_by ON exported_reports(requested_by_user_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_type ON financial_transactions(type)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_date ON financial_transactions(transaction_date DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_status ON financial_transactions(status)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_payment_method ON financial_transactions(payment_method)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_category ON financial_transactions(category)`,
		`CREATE INDEX IF NOT EXISTS idx_financial_transactions_created_by ON financial_transactions(created_by_user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_products_status_name ON products(status, name)`,
		`CREATE INDEX IF NOT EXISTS idx_products_name_trgm ON products(name)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_product_created ON sales(product_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_status_created ON sales(status, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_sales_financial_transaction ON sales(financial_transaction_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_action_created ON audit_logs(action, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_user_id ON audit_logs(actor_user_id)`,
		`CREATE OR REPLACE FUNCTION enforce_user_area_assignment_rules()
			RETURNS trigger AS $$
			BEGIN
				IF NEW.deleted_at IS NULL THEN
					IF (
						SELECT COUNT(*)
						FROM user_area_assignments
						WHERE user_id = NEW.user_id
						  AND deleted_at IS NULL
						  AND id IS DISTINCT FROM NEW.id
					) >= 2 THEN
						RAISE EXCEPTION 'user_area_limit_exceeded';
					END IF;
				END IF;
				RETURN NEW;
			END;
			$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS trg_user_area_assignment_rules ON user_area_assignments`,
		`CREATE TRIGGER trg_user_area_assignment_rules
			BEFORE INSERT OR UPDATE OF user_id, area_id, is_manager, deleted_at
			ON user_area_assignments
			FOR EACH ROW
			EXECUTE FUNCTION enforce_user_area_assignment_rules()`,
		`CREATE OR REPLACE FUNCTION enforce_user_manager_assignment_rules()
			RETURNS trigger AS $$
			BEGIN
				IF NEW.deleted_at IS NULL THEN
					IF NOT EXISTS (
						SELECT 1
						FROM user_area_assignments
						WHERE user_id = NEW.user_id
						  AND area_id = NEW.area_id
						  AND deleted_at IS NULL
					) THEN
						RAISE EXCEPTION 'manager_area_must_be_member_area';
					END IF;
				END IF;
				RETURN NEW;
			END;
			$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS trg_user_manager_assignment_rules ON user_manager_assignments`,
		`CREATE TRIGGER trg_user_manager_assignment_rules
			BEFORE INSERT OR UPDATE OF user_id, area_id, deleted_at
			ON user_manager_assignments
			FOR EACH ROW
			EXECUTE FUNCTION enforce_user_manager_assignment_rules()`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_member_identity_cpf_normalized_unique ON member_identity_records(cpf_normalized) WHERE cpf_normalized IS NOT NULL`,
	}

	for i, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("aplicar schema automático no statement %d (%s): %w", i+1, statementSummary(stmt), err)
		}
	}
	return nil
}

func statementSummary(stmt string) string {
	stmt = strings.Join(strings.Fields(stmt), " ")
	if len(stmt) > 120 {
		return stmt[:117] + "..."
	}
	return stmt
}
