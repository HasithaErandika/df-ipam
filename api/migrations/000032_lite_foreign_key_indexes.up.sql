-- Indexes on foreign keys that had none. Deleting or archiving a segment, device,
-- address, reservation or environment otherwise scans the whole child table to
-- clear or check its references. Partial, as most of these columns are often empty.
-- Columns that point at users (created_by and the like) are left out: users are
-- deactivated, not deleted. reservations.owner_id is the exception: lists filter on it.
CREATE INDEX IF NOT EXISTS alerts_device_idx ON alerts (device_id) WHERE device_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS alerts_ip_address_idx ON alerts (ip_address_id) WHERE ip_address_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS alerts_segment_idx ON alerts (segment_id) WHERE segment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ip_addresses_reservation_idx ON ip_addresses (reservation_id) WHERE reservation_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ip_requests_segment_idx ON ip_requests (segment_id) WHERE segment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ip_requests_assigned_ip_idx ON ip_requests (assigned_ip_id) WHERE assigned_ip_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS ip_requests_environment_idx ON ip_requests (environment_id) WHERE environment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS segments_default_environment_idx ON segments (default_environment_id) WHERE default_environment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS reservations_owner_idx ON reservations (owner_id) WHERE owner_id IS NOT NULL;
