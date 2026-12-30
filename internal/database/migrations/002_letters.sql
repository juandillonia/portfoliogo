-- Cartas que llegan por lechuza. Primero se guardan y después se envían:
-- si el mail falla, la carta no se pierde y se vuelve a intentar.

CREATE TABLE letters (
	id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	name            text NOT NULL,
	email           text NOT NULL,
	message         text NOT NULL,
	language        text NOT NULL,
	-- Huella del remitente para limitar abusos. No guarda la IP.
	sender_hash     text NOT NULL,
	created_at      timestamptz NOT NULL DEFAULT now(),
	sent_at         timestamptz,
	attempts        int NOT NULL DEFAULT 0,
	next_attempt_at timestamptz NOT NULL DEFAULT now(),
	last_error      text NOT NULL DEFAULT ''
);

CREATE INDEX letters_pending ON letters (next_attempt_at)
	WHERE sent_at IS NULL;
CREATE INDEX letters_by_sender ON letters (sender_hash, created_at);
