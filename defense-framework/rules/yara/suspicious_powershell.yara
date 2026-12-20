rule Suspicious_PowerShell_EncodedCommand
{
    meta:
        description = "Detects base64-encoded PowerShell commands"
        author = "Defense Framework"
        date = "2026-12-20"
    strings:
        $encoded1 = /-enc [A-Za-z0-9+/=]{20,}/i
        $encoded2 = /-encodedcommand [A-Za-z0-9+/=]{20,}/i
        $bypass = /-ExecutionPolicy Bypass/i
    condition:
        any of ($encoded*) or $bypass
}
