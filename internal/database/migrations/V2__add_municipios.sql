-- Provinces and municipalities (INE codes)
CREATE TABLE IF NOT EXISTS provincia (
    id          VARCHAR(2)   PRIMARY KEY,
    nombre      VARCHAR(100) NOT NULL,
    created_at  TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS municipio (
    id            VARCHAR(5)   PRIMARY KEY,
    provincia_id  VARCHAR(2)   NOT NULL REFERENCES provincia(id),
    nombre        VARCHAR(200) NOT NULL,
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_municipio_provincia ON municipio(provincia_id);
CREATE INDEX IF NOT EXISTS idx_municipio_nombre ON municipio(nombre);

-- Subcategoria column on peticion (if missing)
ALTER TABLE peticion ADD COLUMN IF NOT EXISTS subcategoria VARCHAR(100);
CREATE INDEX IF NOT EXISTS idx_peticion_subcategoria ON peticion(ayuntamiento_id, subcategoria);

-- Ensure ciudadano has rol column (CITIZEN/ADMIN/SUPER_ADMIN)
ALTER TABLE ciudadano ADD COLUMN IF NOT EXISTS rol VARCHAR(20) NOT NULL DEFAULT 'CITIZEN';

-- Add admin reference to ayuntamiento
ALTER TABLE ayuntamiento ADD COLUMN IF NOT EXISTS admin_ciudadano_id BIGINT REFERENCES ciudadano(id);

-- Index for role lookups
CREATE INDEX IF NOT EXISTS idx_ciudadano_rol ON ciudadano(rol);
CREATE INDEX IF NOT EXISTS idx_ciudadano_rol_ayuntamiento ON ciudadano(ayuntamiento_id, rol);

-- Seed: 52 Spanish provinces
INSERT INTO provincia (id, nombre) VALUES ('01', 'Álava') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('02', 'Albacete') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('03', 'Alicante') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('04', 'Almería') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('05', 'Ávila') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('06', 'Badajoz') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('07', 'Illes Balears') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('08', 'Barcelona') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('09', 'Burgos') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('10', 'Cáceres') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('11', 'Cádiz') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('12', 'Castellón') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('13', 'Ciudad Real') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('14', 'Córdoba') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('15', 'A Coruña') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('16', 'Cuenca') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('17', 'Girona') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('18', 'Granada') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('19', 'Guadalajara') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('20', 'Guipúzcoa') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('21', 'Huelva') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('22', 'Huesca') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('23', 'Jaén') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('24', 'León') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('25', 'Lleida') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('26', 'La Rioja') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('27', 'Lugo') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('28', 'Madrid') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('29', 'Málaga') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('30', 'Murcia') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('31', 'Navarra') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('32', 'Ourense') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('33', 'Asturias') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('34', 'Palencia') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('35', 'Las Palmas') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('36', 'Pontevedra') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('37', 'Salamanca') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('38', 'Santa Cruz de Tenerife') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('39', 'Cantabria') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('40', 'Segovia') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('41', 'Sevilla') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('42', 'Soria') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('43', 'Tarragona') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('44', 'Teruel') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('45', 'Toledo') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('46', 'Valencia') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('47', 'Valladolid') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('48', 'Vizcaya') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('49', 'Zamora') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('50', 'Zaragoza') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('51', 'Ceuta') ON CONFLICT (id) DO NOTHING;
INSERT INTO provincia (id, nombre) VALUES ('52', 'Melilla') ON CONFLICT (id) DO NOTHING;

-- Seed: Elda municipality in Alicante
INSERT INTO municipio (id, provincia_id, nombre) VALUES ('03066', '03', 'Elda') ON CONFLICT (id) DO NOTHING;
INSERT INTO municipio (id, provincia_id, nombre) VALUES ('28079', '28', 'Madrid') ON CONFLICT (id) DO NOTHING;
INSERT INTO municipio (id, provincia_id, nombre) VALUES ('46250', '46', 'Valencia') ON CONFLICT (id) DO NOTHING;
