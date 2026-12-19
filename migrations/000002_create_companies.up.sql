CREATE TABLE companies (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    ats_provider VARCHAR(50) NOT NULL
        CHECK (ats_provider IN ('greenhouse', 'lever')),
    board_token VARCHAR(255) NOT NULL,
    website TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_ats_board
        UNIQUE (ats_provider, board_token)
);

CREATE INDEX idx_companies_active
ON companies(is_active);