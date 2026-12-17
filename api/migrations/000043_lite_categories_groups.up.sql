-- The user group the firewall gives a VPN session, next to its username.
ALTER TABLE vpn_sessions ADD COLUMN user_group text NOT NULL DEFAULT '' CHECK (length(user_group) <= 200);

-- What kind of software an installed item is, from its name, publisher and
-- where it was found. One definition for the server details and All
-- software. The first rule that matches wins; anything else is Other.
CREATE FUNCTION software_category(name text, publisher text, kind text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
  SELECT CASE
    WHEN kind = 'role' THEN 'Windows Server roles'
    WHEN x ~ '(kaspersky|eset|symantec|norton|mcafee|sophos|trend micro|bitdefender|malwarebytes|crowdstrike|sentinel ?one|carbon black|cylance|windows defender|microsoft defender|clamav|forticlient|fortiedr|wazuh|ossec|osquery|nessus|tenable|qualys|rapid7|fail2ban|apparmor|selinux|auditd|rkhunter|chkrootkit|\maide\M|ufw|firewalld|cortex xdr|trellix|webroot|avast|\mavg\M|f-secure|panda security|checkpoint|check point|zscaler|netskope)' THEN 'Security and antivirus'
    WHEN x ~ '(teamviewer|anydesk|\mvnc\M|tightvnc|ultravnc|realvnc|rustdesk|xrdp|splashtop|screenconnect|connectwise control|remote desktop|openssh|\mssh\M|putty|winscp|mobaxterm|bomgar|beyondtrust)' THEN 'Remote access'
    WHEN x ~ '(veeam|acronis|commvault|veritas|backup exec|bacula|bareos|restic|borgbackup|duplicati|arcserve|cohesity|rubrik|nakivo|\mbackup\M)' THEN 'Backup'
    WHEN x ~ '(sql server|\mmssql|management studio|\mssms\M|mysql|mariadb|postgres|oracle database|oracle client|instant ?client|mongodb|\mredis(-server|-tools)?\M|elasticsearch|opensearch|cassandra|couchdb|\mdb2\M|influxdb|clickhouse|memcached)' THEN 'Databases'
    WHEN x ~ '(\mapache2?\M|\mhttpd\M|nginx|internet information services|\miis\M|tomcat|jboss|wildfly|weblogic|websphere|haproxy|\mcaddy\M|lighttpd|squid|varnish|traefik|php-fpm|\mexchange server)' THEN 'Web and application servers'
    WHEN x ~ '(vmware|virtualbox|hyper-v|\mdocker|containerd|podman|\mkvm\M|\mqemu|libvirt|\mlxd\M|\mlxc\M|kubernetes|kubelet|kubectl|\mk3s\M|\mxen\M|proxmox|citrix)' THEN 'Virtualisation and containers'
    WHEN x ~ '(zabbix|nagios|icinga|prometheus|node[-_]exporter|grafana|datadog|new ?relic|splunk|elastic agent|filebeat|winlogbeat|metricbeat|fluent|telegraf|\msysmon\M|snmpd?\M|\mprtg\M|solarwinds|manageengine|tanium|configuration manager|\msccm\M|intune|\mlansweeper|ninja ?rmm|atera|kaseya|qemu-guest-agent|open-vm-tools|vmware tools|waagent|walinuxagent|amazon-ssm|ssm agent|cloud-init|google-guest|azure (monitor|arc|connected))' THEN 'Monitoring and management agents'
    WHEN x ~ '(microsoft 365|office 16|microsoft office|\mword\M|\mexcel\M|outlook|powerpoint|onenote|\mteams\M|\mzoom\M|webex|skype|adobe acrobat|acrobat reader|foxit|libreoffice|openoffice|7-zip|winrar|\mwinzip|notepad\+\+|onedrive|dropbox|google drive)' THEN 'Office and productivity'
    WHEN x ~ '(google chrome|chromium|firefox|microsoft edge|\medge\M|\mbrave\M|\mopera\M|vivaldi|internet explorer)' THEN 'Web browsers'
    WHEN x ~ '(visual studio|vscode|^code( |$)|jetbrains|intellij|pycharm|android-studio|android studio|eclipse|netbeans|\mbruno\M|http toolkit|insomnia|sonar|\mgit\M|\mgit-|github|sourcetree|tortoise|\mgcc\M|\mg\+\+\M|\mclang|\mcmake\M|\mmake\M|build-essential|terraform|ansible|\mhelm\M|postman|sql developer|dbeaver|\mnpm\M|\myarn\M|maven|gradle|-dev\M|-devel\M)' THEN 'Development tools'
    WHEN x ~ '(\mjava\M|\mjre\M|\mjdk\M|openjdk|\.net|dotnet|aspnet|visual c\+\+|vc_?redist|redistributable|^python[0-9.]*( |$)|^python[0-9.]*-minimal|^(nodejs|node|ruby[0-9.]*|perl|php[0-9.]*|golang[0-9.-]*|erlang|lua[0-9.]*|mono-runtime)( |$)|^python [0-9]|^node\.js|powershell|directx)' THEN 'Runtimes and frameworks'
    WHEN x ~ '(driver|firmware|chipset|microcode|nvidia|realtek|broadcom|intel\(r\)|\mintel\M|\mamd\M|qlogic|emulex|mellanox|\mhp (ilo|support)|dell (openmanage|command)|idrac|lenovo|smart array|\mraid\M)' THEN 'Drivers and hardware'
    WHEN x ~ '(discord|telegram|\mslack\M|whatsapp|\msignal\M|thunderbird|\mviber\M|element-desktop|microsoft teams)' THEN 'Communication'
    WHEN x ~ '(\mvlc\M|kdenlive|\mgimp\M|inkscape|\mobs\M|obs-studio|audacity|blender|handbrake|spotify|photoshop|illustrator|premiere|davinci)' THEN 'Media and graphics'
    WHEN kind = 'snap' AND x ~ '^(core[0-9]*|bare|snapd|snap-store|gnome-|gtk-|mesa-|kf[0-9]+-|lxqt-|ffmpeg-|prompting-client|desktop-security-center|firmware-updater)' THEN 'Operating system and libraries'
    WHEN kind = 'package' AND x ~ '^(lib|linux-|kernel|systemd|glibc|coreutils|util-linux|bash\M|grub|base-|ubuntu-|debian-|rhel-|redhat-|centos-|rocky-|alma|fedora-|apt|dpkg|rpm|yum|dnf|python3?-|perl-|gir1|fonts?-|xserver|x11|mesa|gnome|kde|gtk|qt|dbus|udev|polkit|network-?manager|openssl|ca-certificates|tzdata|locales|cron|rsyslog|logrotate|sudo|tar\M|gzip|bzip2|xz|zlib|ncurses|readline|e2fsprogs|lvm2|mdadm|parted|iproute|iptables|nftables|net-tools|iputils|curl|wget|less|vim|nano|man-?db|ubuntu|snapd|plymouth|sensible|adduser|passwd|login|shadow|procps|psmisc|findutils|grep|sed|gawk|mawk|diffutils|debconf|init|lsb|keyboard|console|kbd|bsdutils|hostname|ifupdown|isc-dhcp|netplan|openssh|pci|usb|acl|attr|keyutils|kmod|libc)' THEN 'Operating system and libraries'
    WHEN kind = 'package' THEN 'Operating system and libraries'
    ELSE 'Other'
  END
  FROM (SELECT lower(coalesce(name, '') || ' ' || coalesce(publisher, '')) AS x) t
$$;
GRANT EXECUTE ON FUNCTION software_category(text, text, text) TO dfipam_app;
