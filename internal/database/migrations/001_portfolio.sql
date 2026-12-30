-- Contenido del portfolio.
-- Los textos en dos idiomas se guardan como {"es": ..., "en": ...}.
-- "position" es el orden en que aparecen en el sitio.

CREATE TABLE profile (
	-- Una sola fila: hay un solo mago en este portfolio.
	only_one  boolean PRIMARY KEY DEFAULT true CHECK (only_one),
	name      text  NOT NULL,
	role      jsonb NOT NULL,
	location  jsonb NOT NULL,
	summary   jsonb NOT NULL,
	about     jsonb NOT NULL,
	languages jsonb NOT NULL,
	linkedin  text  NOT NULL
);

CREATE TABLE experiences (
	id         text PRIMARY KEY,
	position   int   NOT NULL,
	company    text  NOT NULL,
	role       jsonb NOT NULL,
	period     jsonb NOT NULL,
	highlights jsonb NOT NULL,
	tags       jsonb NOT NULL
);

CREATE TABLE projects (
	id          text PRIMARY KEY,
	position    int   NOT NULL,
	name        jsonb NOT NULL,
	kind        jsonb NOT NULL,
	tagline     jsonb NOT NULL,
	description jsonb NOT NULL,
	tags        jsonb NOT NULL,
	url         text  NOT NULL DEFAULT ''
);

CREATE TABLE hobbies (
	id          text PRIMARY KEY,
	position    int   NOT NULL,
	patronus    text  NOT NULL,
	name        jsonb NOT NULL,
	description jsonb NOT NULL
);

CREATE TABLE education (
	id       text PRIMARY KEY,
	position int   NOT NULL,
	title    jsonb NOT NULL,
	place    text  NOT NULL,
	period   jsonb NOT NULL
);

CREATE TABLE skills (
	id       text PRIMARY KEY,
	position int   NOT NULL,
	name     jsonb NOT NULL,
	items    jsonb NOT NULL
);
