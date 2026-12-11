CREATE TABLE IF NOT EXISTS public.user_sessions(
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    CONSTRAINT fk_user_sessions_user
        FOREIGN KEY (user_id)
        REFERENCES public.users(id)
        ON DELETE CASCADE,

    CONSTRAINT chk_user_sessions_expires_at
        CHECK (expires_at > created_at)
);

CREATE INDEX idx_user_sessions_user_id
ON public.user_sessions(user_id);

CREATE TABLE IF NOT EXISTS public.refresh_tokens(
    id UUID PRIMARY KEY,
    session_id  UUID NOT NULL,
    token_hash BYTEA NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    replaced_by_id UUID,

    CONSTRAINT fk_refresh_tokens_session
        FOREIGN KEY (session_id)
        REFERENCES public.user_sessions(id)
        ON DELETE CASCADE,
    
    CONSTRAINT chk_refresh_tokens_expires_at
        CHECK (expires_at > created_at),

    CONSTRAINT chk_refresh_tokens_replaced_by_id
        CHECK (replaced_by_id IS NULL OR replaced_by_id <> id),

    CONSTRAINT uq_refresh_tokens_session_replaced_by_id
        UNIQUE (session_id, id),

    CONSTRAINT fk_refresh_tokens_session_id
        FOREIGN KEY (session_id, replace_by_id)
        REFERENCES public.refresh_tokens(session_id, id)
);


CREATE INDEX idx_refresh_tokens_session_id
ON public.refresh_tokens(session_id);
