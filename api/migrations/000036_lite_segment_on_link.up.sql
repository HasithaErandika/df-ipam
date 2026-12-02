-- Whether the scanner's server has an address on the segment's network, as
-- with a trunk port carrying the floor VLANs. There it reads every MAC from
-- its own ARP table, even for devices that drop ping. NULL until scanned.
ALTER TABLE segments ADD COLUMN on_link boolean;
