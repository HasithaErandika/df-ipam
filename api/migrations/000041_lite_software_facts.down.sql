DROP INDEX server_software_read_at_idx;
ALTER TABLE server_software DROP COLUMN facts, DROP COLUMN changes;
