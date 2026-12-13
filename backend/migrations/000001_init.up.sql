-- Fungsi trigger untuk mengisi kolom updated_at secara otomatis.
-- Pemakaian: CREATE TRIGGER <tabel>_set_updated_at BEFORE UPDATE ON <tabel>
--            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$;
