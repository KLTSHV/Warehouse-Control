 DROP TRIGGER IF EXISTS trg_items_audit ON items;
DROP FUNCTION IF EXISTS audit_items();

DROP TABLE IF EXISTS item_history;
DROP TABLE IF EXISTS items;