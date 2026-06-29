-- V1__init_schema.sql
-- Matches the Java project schema exactly

CREATE TABLE ayuntamiento (
    id          BIGSERIAL    PRIMARY KEY,
    nombre      VARCHAR(255) NOT NULL,
    cif         VARCHAR(20)  NOT NULL UNIQUE,
    email       VARCHAR(255),
    telefono    VARCHAR(20),
    direccion   TEXT,
    activo      BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE ciudadano (
    id              BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    nombre          VARCHAR(100) NOT NULL,
    apellidos       VARCHAR(200) NOT NULL,
    email           VARCHAR(255) NOT NULL UNIQUE,
    password_hash   VARCHAR(255) NOT NULL DEFAULT '',
    role            VARCHAR(50)  NOT NULL DEFAULT 'ciudadano',
    telefono        VARCHAR(20),
    direccion       TEXT,
    fecha_nacimiento DATE,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE encuesta (
    id              BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    titulo          VARCHAR(255) NOT NULL,
    descripcion     TEXT,
    fecha_inicio    DATE         NOT NULL,
    fecha_fin       DATE         NOT NULL,
    activa          BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE pregunta (
    id              BIGSERIAL    PRIMARY KEY,
    encuesta_id     BIGINT       NOT NULL REFERENCES encuesta(id) ON DELETE CASCADE,
    texto           TEXT         NOT NULL,
    tipo            VARCHAR(50)  NOT NULL DEFAULT 'text',
    orden           INT          NOT NULL DEFAULT 0,
    opciones        JSONB,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE respuesta (
    id              BIGSERIAL    PRIMARY KEY,
    pregunta_id     BIGINT       NOT NULL REFERENCES pregunta(id) ON DELETE CASCADE,
    ciudadano_id    BIGINT       NOT NULL REFERENCES ciudadano(id),
    valor_texto     TEXT,
    valor_numerico  INT,
    valor_booleano  BOOLEAN,
    respuesta_json  JSONB,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    UNIQUE (pregunta_id, ciudadano_id)
);

CREATE TABLE peticion (
    id                  BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id     BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    ciudadano_id        BIGINT       NOT NULL REFERENCES ciudadano(id),
    titulo              VARCHAR(200) NOT NULL,
    descripcion_raw     TEXT         NOT NULL,
    descripcion_procesada TEXT,
    categoria           VARCHAR(100) NOT NULL DEFAULT 'otros',
    subcategoria        VARCHAR(100),
    metadatos           JSONB,
    estado              VARCHAR(50)  NOT NULL DEFAULT 'PENDIENTE',
    status_reason       TEXT,
    votos_positivos     INT          NOT NULL DEFAULT 0,
    votos_negativos     INT          NOT NULL DEFAULT 0,
    latitud             DOUBLE PRECISION,
    longitud            DOUBLE PRECISION,
    created_at          TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE voto (
    id              BIGSERIAL    PRIMARY KEY,
    peticion_id     BIGINT       NOT NULL REFERENCES peticion(id) ON DELETE CASCADE,
    ciudadano_id    BIGINT       NOT NULL REFERENCES ciudadano(id),
    tipo            VARCHAR(10)  NOT NULL,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    UNIQUE (peticion_id, ciudadano_id)
);

CREATE TABLE comentario (
    id          BIGSERIAL    PRIMARY KEY,
    peticion_id BIGINT       NOT NULL REFERENCES peticion(id) ON DELETE CASCADE,
    ciudadano_id BIGINT      NOT NULL REFERENCES ciudadano(id),
    texto       TEXT         NOT NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE presupuesto (
    id              BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    anio            INT          NOT NULL,
    total           NUMERIC(15,2) NOT NULL DEFAULT 0,
    descripcion     TEXT,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    UNIQUE(ayuntamiento_id, anio)
);

CREATE TABLE asignacion_presupuesto (
    id              BIGSERIAL    PRIMARY KEY,
    presupuesto_id  BIGINT       NOT NULL REFERENCES presupuesto(id) ON DELETE CASCADE,
    categoria       VARCHAR(100) NOT NULL,
    monto           NUMERIC(15,2) NOT NULL DEFAULT 0,
    descripcion     TEXT
);

CREATE TABLE activity_log (
    id              BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    ciudadano_id    BIGINT       NOT NULL REFERENCES ciudadano(id),
    accion          VARCHAR(100) NOT NULL,
    detalle         TEXT,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE app_setting (
    id      BIGSERIAL    PRIMARY KEY,
    clave   VARCHAR(255) NOT NULL UNIQUE,
    valor   TEXT         NOT NULL DEFAULT ''
);

CREATE TABLE improvement_log (
    id              BIGSERIAL    PRIMARY KEY,
    ayuntamiento_id BIGINT       NOT NULL REFERENCES ayuntamiento(id),
    titulo          VARCHAR(255) NOT NULL,
    texto           TEXT,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_ciudadano_ayuntamiento  ON ciudadano(ayuntamiento_id);
CREATE INDEX idx_encuesta_ayuntamiento   ON encuesta(ayuntamiento_id);
CREATE INDEX idx_pregunta_encuesta       ON pregunta(encuesta_id);
CREATE INDEX idx_respuesta_pregunta      ON respuesta(pregunta_id);
CREATE INDEX idx_peticion_ayuntamiento   ON peticion(ayuntamiento_id);
CREATE INDEX idx_peticion_ciudadano      ON peticion(ciudadano_id);
CREATE INDEX idx_peticion_categoria      ON peticion(ayuntamiento_id, categoria);
CREATE INDEX idx_peticion_estado         ON peticion(ayuntamiento_id, estado);
CREATE INDEX idx_voto_peticion           ON voto(peticion_id);
CREATE INDEX idx_voto_ciudadano          ON voto(ciudadano_id);
CREATE INDEX idx_comentario_peticion     ON comentario(peticion_id);
CREATE INDEX idx_activity_log_ayto       ON activity_log(ayuntamiento_id);
CREATE INDEX idx_improvement_log_ayto    ON improvement_log(ayuntamiento_id);

-- Seed data: default municipality
INSERT INTO ayuntamiento (id, nombre, cif, email, activo) VALUES
(1, 'Elda', 'E-99999999', 'info@elda.es', TRUE),
(2, 'Madrid', 'E-88888888', 'info@madrid.es', TRUE),
(3, 'Valencia', 'E-77777777', 'info@valencia.es', TRUE);

-- Seed data: default citizens
INSERT INTO ciudadano (id, ayuntamiento_id, nombre, apellidos, email, password_hash, role) VALUES
(1, 1, 'María', 'García López', 'maria@test.com', '$2a$10$dummyhash', 'ciudadano'),
(2, 1, 'Carlos', 'Martínez Ruiz', 'carlos@test.com', '$2a$10$dummyhash', 'ciudadano'),
(3, 1, 'Admin', 'Municipal', 'admin@elda.es', '$2a$10$dummyhash', 'admin');
