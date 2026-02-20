CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS items (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  sku text NOT NULL UNIQUE,
  name text NOT NULL,
  quantity integer NOT NULL CHECK (quantity >= 0),
  location text NOT NULL,
  price_rubles bigint NOT NULL CHECK (price_rubles >= 0),

  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS item_history (
  id bigserial PRIMARY KEY,
  item_id uuid NOT NULL,
  action text NOT NULL CHECK (action IN ('INSERT','UPDATE','DELETE')),
  changed_at timestamptz NOT NULL DEFAULT now(),
  changed_by text NOT NULL,
  old_data jsonb,
  new_data jsonb
);

CREATE INDEX IF NOT EXISTS idx_items_name ON items(name);
CREATE INDEX IF NOT EXISTS idx_items_sku ON items(sku);
CREATE INDEX IF NOT EXISTS idx_hist_item ON item_history(item_id, changed_at DESC);
CREATE INDEX IF NOT EXISTS idx_hist_actor ON item_history(changed_by);
CREATE INDEX IF NOT EXISTS idx_hist_action ON item_history(action);
CREATE INDEX IF NOT EXISTS idx_hist_changed_at ON item_history(changed_at);

CREATE OR REPLACE FUNCTION audit_items()
RETURNS trigger AS $$
DECLARE
  actor text;
BEGIN
  actor := current_setting('app.actor', true);
  IF actor IS NULL OR actor = '' THEN
    actor := 'unknown';
  END IF;

  IF TG_OP = 'INSERT' THEN
    INSERT INTO item_history(item_id, action, changed_by, old_data, new_data)
    VALUES (NEW.id, 'INSERT', actor, NULL, to_jsonb(NEW));
    RETURN NEW;
  ELSIF TG_OP = 'UPDATE' THEN
    INSERT INTO item_history(item_id, action, changed_by, old_data, new_data)
    VALUES (NEW.id, 'UPDATE', actor, to_jsonb(OLD), to_jsonb(NEW));
    NEW.updated_at := now();
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    INSERT INTO item_history(item_id, action, changed_by, old_data, new_data)
    VALUES (OLD.id, 'DELETE', actor, to_jsonb(OLD), NULL);
    RETURN OLD;
  END IF;

  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_audit ON items;

CREATE TRIGGER trg_items_audit
AFTER INSERT OR UPDATE OR DELETE ON items
FOR EACH ROW
EXECUTE FUNCTION audit_items();