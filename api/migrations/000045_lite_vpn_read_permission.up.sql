-- Read now on Firewall › VPN contacts the FortiGate, so it gets its own
-- permission instead of riding on vpn:view, which only shows the history.
--   vpn:read  read the firewall's VPN lists at once (Read now)
-- Roles that see the VPN and already change the network or the register keep
-- Read now; view-only roles (such as security auditor) now see the history,
-- which the schedule still reads every two minutes, without asking for reads.
-- Administrator has full access already.
UPDATE roles SET permissions = permissions || '{vpn:read}'
  WHERE NOT full_access AND 'vpn:view' = ANY(permissions) AND NOT ('vpn:read' = ANY(permissions))
    AND ('network:manage' = ANY(permissions) OR 'inventory:edit' = ANY(permissions));
