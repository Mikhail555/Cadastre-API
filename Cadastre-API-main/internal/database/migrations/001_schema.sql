CREATE TABLE users (
 id bigserial PRIMARY KEY, login text NOT NULL, email text NOT NULL, password_hash text NOT NULL,
 role text NOT NULL DEFAULT 'user' CHECK(role IN ('user','registrar','admin')),
 blocked boolean NOT NULL DEFAULT false, version bigint NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX login_unique ON users(lower(login));
CREATE UNIQUE INDEX email_unique ON users(lower(email));

CREATE TABLE regions (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE districts (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 parent_id bigint NOT NULL REFERENCES regions, UNIQUE(id,parent_id),
 UNIQUE(parent_id,name)
);
CREATE TABLE settlements (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 parent_id bigint NOT NULL REFERENCES districts, UNIQUE(id,parent_id),
 UNIQUE(parent_id,name)
);
CREATE TABLE land_categories (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE land_purposes (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 parent_id bigint NOT NULL REFERENCES land_categories, UNIQUE(id,parent_id),
 UNIQUE(parent_id,name)
);
CREATE TABLE ownership_types (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE right_types (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 temporary boolean NOT NULL DEFAULT false,
 UNIQUE(name)
);
CREATE TABLE owner_types (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE encumbrance_types (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE document_types (
 id bigserial PRIMARY KEY, name text NOT NULL CHECK(trim(name)<>''), active boolean NOT NULL DEFAULT true,
 
 UNIQUE(name)
);
CREATE TABLE owners (
 id bigserial PRIMARY KEY, name text NOT NULL, type_id bigint NOT NULL REFERENCES owner_types,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE land_plots (
 id bigserial PRIMARY KEY, number text UNIQUE NOT NULL CHECK(number ~ '^[0-9]{2}-[0-9]{3}-[0-9]{3}-[0-9]{3,6}$'),
 region_id bigint NOT NULL REFERENCES regions, district_id bigint NOT NULL, settlement_id bigint NOT NULL,
 FOREIGN KEY(district_id,region_id) REFERENCES districts(id,parent_id),
 FOREIGN KEY(settlement_id,district_id) REFERENCES settlements(id,parent_id),
 address text NOT NULL, area numeric(14,2) NOT NULL CHECK(area>0),
 hectares numeric(16,6) GENERATED ALWAYS AS (area/10000) STORED,
 category_id bigint NOT NULL REFERENCES land_categories, purpose_id bigint NOT NULL,
 FOREIGN KEY(purpose_id,category_id) REFERENCES land_purposes(id,parent_id),
 ownership_id bigint NOT NULL REFERENCES ownership_types, right_id bigint NOT NULL REFERENCES right_types,
 owner_id bigint NOT NULL REFERENCES owners, cost numeric(16,2) NOT NULL CHECK(cost>=0),
 divisible boolean NOT NULL, start_date date, end_date date,
 CHECK((start_date IS NULL AND end_date IS NULL) OR (start_date IS NOT NULL AND end_date IS NOT NULL AND start_date<end_date)),
 geometry jsonb NOT NULL CHECK(geometry ? 'type' AND geometry->>'type'='Polygon' AND geometry ? 'coordinates'),
 status text NOT NULL CHECK(status IN ('draft','registered','archived')),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 registered_at timestamptz, created_by bigint NOT NULL REFERENCES users, updated_by bigint NOT NULL REFERENCES users,
 archive_kind text CHECK(archive_kind IN ('manual','split','merge')), archive_reason text, archived_at timestamptz,
 previous_status text, CHECK((status='archived')=(archive_kind IS NOT NULL))
);
CREATE INDEX plots_region ON land_plots(region_id,district_id,settlement_id);
CREATE INDEX plots_category ON land_plots(category_id,purpose_id);
CREATE INDEX plots_status ON land_plots(status,registered_at);
CREATE INDEX plots_owner ON land_plots(owner_id);
CREATE TABLE documents (
 id bigserial PRIMARY KEY, plot_id bigint NOT NULL REFERENCES land_plots, type_id bigint NOT NULL REFERENCES document_types,
 number text NOT NULL, issued date NOT NULL, issuer text NOT NULL, description text NOT NULL DEFAULT '', UNIQUE(plot_id,type_id,number)
);
CREATE TABLE encumbrances (
 id bigserial PRIMARY KEY, plot_id bigint NOT NULL REFERENCES land_plots, type_id bigint NOT NULL REFERENCES encumbrance_types,
 description text NOT NULL, basis text NOT NULL, start_date date NOT NULL, end_date date CHECK(end_date>=start_date),
 created_by bigint NOT NULL REFERENCES users, released_at timestamptz, released_by bigint REFERENCES users
);
CREATE INDEX enc_plot ON encumbrances(plot_id);
CREATE VIEW restrictions AS SELECT e.*, CASE WHEN released_at IS NOT NULL THEN 'released'
 WHEN end_date<current_date THEN 'expired' WHEN start_date>current_date THEN 'scheduled' ELSE 'active' END AS status
 FROM encumbrances e;
CREATE TABLE land_plot_operations (
 id bigserial PRIMARY KEY, kind text NOT NULL CHECK(kind IN ('split','merge')),
 user_id bigint NOT NULL REFERENCES users, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE land_plot_operation_sources (
 operation_id bigint NOT NULL REFERENCES land_plot_operations, plot_id bigint UNIQUE NOT NULL REFERENCES land_plots,
 PRIMARY KEY(operation_id,plot_id)
);
CREATE TABLE land_plot_operation_results (
 operation_id bigint NOT NULL REFERENCES land_plot_operations, plot_id bigint UNIQUE NOT NULL REFERENCES land_plots,
 PRIMARY KEY(operation_id,plot_id)
);
CREATE TABLE audit_logs (
 id bigserial PRIMARY KEY, user_id bigint NOT NULL REFERENCES users, action text NOT NULL, entity text NOT NULL,
 entity_id bigint NOT NULL, plot_id bigint REFERENCES land_plots, old_data jsonb, new_data jsonb,
 created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX audit_plot ON audit_logs(plot_id,id);
CREATE INDEX audit_actor ON audit_logs(user_id,created_at);
CREATE FUNCTION record_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
 before_row jsonb := to_jsonb(OLD) - 'password_hash' - 'version';
 after_row jsonb := to_jsonb(NEW) - 'password_hash' - 'version';
 actor bigint := nullif(current_setting('cad.actor',true),'')::bigint;
 evt text := nullif(current_setting('cad.action',true),'');
 pid bigint;
BEGIN
 IF TG_TABLE_NAME='users' AND TG_OP='INSERT' THEN actor:=NEW.id; evt:='register'; END IF;
 IF TG_TABLE_NAME='users' AND before_row=after_row THEN RETURN NEW; END IF;
 IF TG_TABLE_NAME='land_plots' THEN pid:=NEW.id;
 ELSIF TG_TABLE_NAME IN ('documents','encumbrances') THEN pid:=(after_row->>'plot_id')::bigint; END IF;
 INSERT INTO audit_logs(user_id,action,entity,entity_id,plot_id,old_data,new_data)
 VALUES(actor,coalesce(evt,lower(TG_OP)),TG_TABLE_NAME,NEW.id,pid,before_row,after_row);
 RETURN NEW;
END $$;
CREATE TRIGGER track AFTER INSERT OR UPDATE ON users FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON owners FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON land_plots FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON documents FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON encumbrances FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON land_plot_operations FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON regions FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON districts FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON settlements FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON land_categories FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON land_purposes FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON ownership_types FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON right_types FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON owner_types FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON encumbrance_types FOR EACH ROW EXECUTE FUNCTION record_change();
CREATE TRIGGER track AFTER INSERT OR UPDATE ON document_types FOR EACH ROW EXECUTE FUNCTION record_change();

CREATE VIEW plot_details AS
SELECT p.*, r.name region,d.name district,s.name settlement,c.name category,l.name purpose,
 o.name ownership,t.name AS right_name,h.name AS owner_name,
 EXISTS (SELECT 1 FROM restrictions e WHERE e.plot_id=p.id AND e.status='active') encumbered
FROM land_plots p JOIN regions r ON r.id=p.region_id JOIN districts d ON d.id=p.district_id
JOIN settlements s ON s.id=p.settlement_id JOIN land_categories c ON c.id=p.category_id
JOIN land_purposes l ON l.id=p.purpose_id JOIN ownership_types o ON o.id=p.ownership_id
JOIN right_types t ON t.id=p.right_id JOIN owners h ON h.id=p.owner_id;
