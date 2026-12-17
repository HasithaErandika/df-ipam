UPDATE roles SET permissions = array_remove(array_remove(array_remove(permissions, 'software:view'), 'software:read'), 'vpn:view');
