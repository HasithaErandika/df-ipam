-- Software and the VPN history get their own permissions, so a role can see
-- the network without seeing who connects over VPN, or reading software
-- without being trusted to send passwords to servers.
--   software:view  see installed software (Software page, server details, reports)
--   software:read  read it from servers over SSH or WinRM (sends credentials)
--   vpn:view       VPN users now (Live) and the VPN history: personal data
-- Starting roles get what fits them; Administrator has full access already.
UPDATE roles SET permissions = permissions || '{software:view,software:read,vpn:view}' WHERE key = 'network_engineer';
UPDATE roles SET permissions = permissions || '{software:view,software:read}' WHERE key = 'it_officer';
UPDATE roles SET permissions = permissions || '{software:view,vpn:view}' WHERE key = 'security_auditor';
UPDATE roles SET permissions = permissions || '{software:view}' WHERE key IN ('viewer', 'requester');
-- Other roles keep what they could do before: inventory:view saw software and
-- VPN sessions, inventory:edit read software.
UPDATE roles SET permissions = permissions || '{software:view,vpn:view}'
  WHERE key NOT IN ('admin', 'network_engineer', 'it_officer', 'security_auditor', 'viewer', 'requester') AND 'inventory:view' = ANY(permissions)
    AND NOT ('software:view' = ANY(permissions));
UPDATE roles SET permissions = permissions || '{software:read}'
  WHERE key NOT IN ('admin', 'network_engineer', 'it_officer', 'security_auditor', 'viewer', 'requester') AND 'inventory:edit' = ANY(permissions)
    AND NOT ('software:read' = ANY(permissions));
