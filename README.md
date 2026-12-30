# API del portfolio

Backend en Go y PostgreSQL del portfolio de Juan Cruz Dillon. Entrega el
contenido, los CV y manda las lechuzas por mail. El frontend está en
[portfolio](https://github.com/juandillonia/portfolio).

## Cómo levantarla

Con Docker, la base y la API juntas:

```bash
cp .env.example .env
docker compose up --build
```

Sin Docker, con un PostgreSQL propio y las variables de `.env.example`:

```bash
go run ./cmd/server
go test ./...
```

Al arrancar crea las tablas y carga el contenido. No hay pasos manuales.

## Dónde está cada cosa

```
cmd/server/main.go    Arranque: conecta las piezas de abajo, en orden
internal/
├── config/           Variables de entorno
├── database/         Conexión y migraciones (archivos .sql)
├── portfolio/        Contenido: portfolio.json y su copia en la base
├── letters/          Cartas: validación, guardado y reparto
├── mail/             Envío del mail y su plantilla HTML
└── web/              Rutas, respuestas y límites de uso
cv/                   cv-es.pdf y cv-en.pdf (no se suben al repositorio)
```

## Rutas

| Ruta                 | Qué hace                                       |
| -------------------- | ---------------------------------------------- |
| `GET /api/health`    | Dice si la API y la base responden             |
| `GET /api/portfolio` | Todo el contenido, en los dos idiomas          |
| `GET /api/cv/es`     | Descarga el CV (también `/api/cv/en`)          |
| `POST /api/letters`  | Recibe una carta y la manda por mail           |

## Cómo cambiar el contenido

Editá `internal/portfolio/portfolio.json` y reiniciá la API: ese archivo
manda, y la base se actualiza sola. Cada texto lleva `es` y `en`.

## Las cartas

Primero se guardan en la base y después salen con
[Resend](https://resend.com). Si el mail falla, la carta no se pierde: la
API vuelve a intentar. Hay un límite de 5 por hora por persona y 200 por
día en total.

Este repositorio es público: el mail, las claves y los CV van en `.env` y
en `cv/`, que Git ignora.
