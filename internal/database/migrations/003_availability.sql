-- Si Juan escucha ofertas y de qué tipo. Se muestra en "Sobre mí".
ALTER TABLE profile
	ADD COLUMN availability jsonb NOT NULL
	DEFAULT '{"es": "", "en": ""}';
