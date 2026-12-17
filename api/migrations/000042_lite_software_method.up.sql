-- How a server's software was read: SSH, or WinRM for Windows without
-- OpenSSH (HTTP with NTLM message encryption, or HTTPS). ssh_host_key holds
-- the SSH host key, or the WinRM HTTPS certificate's fingerprint.
ALTER TABLE server_software ADD COLUMN method text NOT NULL DEFAULT 'ssh' CHECK (method IN ('ssh', 'winrm', 'winrm-https'));
