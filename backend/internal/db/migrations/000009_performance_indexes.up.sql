-- Índexs de rendiment i escalabilitat detectats a l'auditoria full-stack.

CREATE INDEX IF NOT EXISTS idx_invoices_tenant_serie_estat
    ON invoices (tenant_id, serie_id, estat);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at
    ON refresh_tokens (expires_at);

CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_expires_at
    ON password_reset_tokens (expires_at);

CREATE INDEX IF NOT EXISTS idx_email_change_tokens_user_pending
    ON email_change_tokens (user_id, created_at DESC)
    WHERE used_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_athletes_tenant_quota
    ON athletes (tenant_id, article_quota_id)
    WHERE article_quota_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_availability_entries_activity
    ON availability_entries (activity_id);

CREATE INDEX IF NOT EXISTS idx_availability_template_entries_activity
    ON availability_template_entries (activity_id);

CREATE INDEX IF NOT EXISTS idx_form_responses_tenant_athlete
    ON form_responses (tenant_id, athlete_id)
    WHERE athlete_id IS NOT NULL;
