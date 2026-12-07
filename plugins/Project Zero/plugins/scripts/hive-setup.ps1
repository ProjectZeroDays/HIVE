#!/usr/bin/env pwsh
# HIVE First-Time Setup Script for Windows
# Handles: AI providers, network settings, Supabase, local DB, cron jobs, operation modes

<#
.SYNOPSIS
    HIVE First-Time Setup - Interactive configuration for HIVE swarm coordination
.DESCRIPTION
    This script performs first-time setup including:
    - Hardware detection and recommended settings
    - AI provider API key configuration
    - Network tunnel setup (Tailscale, Cloudflare Tunnel, ngrok, Opentunnel)
    - Database configuration (Supabase cloud or local SQLite)
    - Operation mode selection (Slow/Medium/Fast/Aggressive)
    - Cron job setup for keepalive
    - Internet exposure configuration
.NOTES
    Author: ProjectZeroDays
    License: AGPL-3.0
#>

[CmdletBinding()]
param(
    [switch]$SkipBuild,
    [switch]$SkipTailscale,
    [switch]$ConfigureTailscale,
    [string]$TailscaleAuthKey,
    [switch]$TailscaleSSH,
    [switch]$NoAlias,
    [string]$GitHubPAT,
    [switch]$SkipGitHubPAT,
    [switch]$SkipProviderKeys,
    [switch]$SkipCapabilities,
    [switch]$SkipHIVE,
    [switch]$SkipAll
)

$ErrorActionPreference = "Stop"
$HIVE_HOME = "$env:USERPROFILE\.hive"
$HIVE_CONFIG = "$env:USERPROFILE\.hive\config.json"
$HIVE_DATA = "$env:USERPROFILE\.hive\data"
$HIVE_LOG = "$env:USERPROFILE\.hive\logs"
$HIVE_BIN = "$env:USERPROFILE\.hive\bin\hive.exe"
$SETUP_COMPLETE_FLAG = "$env:USERPROFILE\.hive\setup.complete"

function Write-Header {
    Write-Host ""
    Write-Host "==============================================" -ForegroundColor Cyan
    Write-Host "  HIVE First-Time Setup / Installer" -ForegroundColor Cyan
    Write-Host "==============================================" -ForegroundColor Cyan
    Write-Host ""
}

function Write-Section {
    param([string]$Title)
    Write-Host ""
    Write-Host "--- $Title ---" -ForegroundColor Yellow
}

function Write-Success {
    param([string]$Message)
    Write-Host "  [OK] $Message" -ForegroundColor Green
}

function Write-Warning {
    param([string]$Message)
    Write-Host "  [!] $Message" -ForegroundColor Yellow
}

function Write-Error {
    param([string]$Message)
    Write-Host "  [X] $Message" -ForegroundColor Red
}

function Detect-System {
    Write-Section "System Detection"
    
    $os = Get-WmiObject -Class Win32_OperatingSystem | Select-Object -First 1
    $cpu = Get-WmiObject -Class Win32_Processor | Select-Object -First 1
    $mem = Get-WmiObject -Class Win32_PhysicalMemory | Measure-Object -Property Capacity -Sum
    
    $osName = $os.Caption
    $osVersion = $os.Version
    $cpuCores = $cpu.NumberOfLogicalProcessors
    $ramGB = [math]::Round($mem.Sum / 1GB, 1)
    $cpuArch = $cpu.Architecture
    
    Write-Host "  OS: $osName $osVersion" -ForegroundColor Gray
    Write-Host "  CPU: $cpuCores cores ($cpuArch)" -ForegroundColor Gray
    Write-Host "  RAM: ${ramGB}GB" -ForegroundColor Gray
    
    # Network detection
    try {
        $publicIP = Invoke-RestMethod -Uri "https://api.ipify.org" -TimeoutSec 10 -ErrorAction Silentlyously
        $localIP = (Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.InterfaceAlias -notlike "*Loopback*" -and $_.IPAddress -notlike "169.254*" } | Select-Object -First 1).IPAddress
    } catch {
        $publicIP = "unknown"
        $localIP = "unknown"
    }
    
    Write-Host "  Local IP: $localIP" -ForegroundColor Gray
    Write-Host "  Public IP: $publicIP" -ForegroundColor Gray
    
    # GPU detection
    $gpu = Get-WmiObject -Class Win32_VideoController | Select-Object -First 1
    $hasGPU = if ($gpu) { $true } else { $false }
    $gpuName = if ($gpu) { $gpu.Name } else { "None detected" }
    Write-Host "  GPU: $gpuName" -ForegroundColor Gray
    
    return @{
        OS = $osName
        OSVersion = $osVersion
        CPUCores = $cpuCores
        RAMGB = $ramGB
        CPUArch = $cpuArch
        LocalIP = $localIP
        PublicIP = $publicIP
        HasGPU = $hasGPU
        GPUName = $gpuName
    }
}

function Get-RecommendedMode {
    param([int]$RAMGB, [int]$CPUCores, [bool]$HasGPU)
    
    if ($RAMGB -lt 8) {
        return @{ Mode = "slow"; Reason = "Low memory detected. Recommended: Slow mode for stealth and resource conservation." }
    } elseif ($RAMGB -lt 16) {
        return @{ Mode = "medium"; Reason = "Medium memory detected. Recommended: Medium mode for balanced operation." }
    } else {
        if ($HasGPU) {
            return @{ Mode = "fast"; Reason = "High memory + GPU detected. Recommended: Fast mode for maximum performance." }
        } else {
            return @{ Mode = "medium"; Reason = "High memory detected. Recommended: Medium mode." }
        }
    }
}

function Configure-AIProviders {
    Write-Section "AI Provider Configuration"
    Write-Host "Configure API keys for AI providers (press Enter to skip):"
    Write-Host ""
    
    $providers = @(
        @{ Name = "OpenRouter"; Key = "OPENROUTER_API_KEY"; URL = "https://openrouter.ai/api/v1" },
        @{ Name = "Anthropic"; Key = "ANTHROPIC_API_KEY"; URL = "https://api.anthropic.com" },
        @{ Name = "OpenAI"; Key = "OPENAI_API_KEY"; URL = "https://api.openai.com/v1" },
        @{ Name = "Ollama"; Key = "OLLAMA_API_KEY"; URL = "http://localhost:11434/v1" },
        @{ Name = "Google Gemini"; Key = "GEMINI_API_KEY"; URL = "https://generativelanguage.googleapis.com/v1beta" },
        @{ Name = "DeepSeek"; Key = "DEEPSEEK_API_KEY"; URL = "https://api.deepseek.com" },
        @{ Name = "Groq"; Key = "GROQ_API_KEY"; URL = "https://api.groq.com/openai/v1" },
        @{ Name = "Mistral"; Key = "MISTRAL_API_KEY"; URL = "https://api.mistral.ai/v1" },
        @{ Name = "Cohere"; Key = "COHERE_API_KEY"; URL = "https://api.cohere.ai/v1" },
        @{ Name = "xAI"; Key = "XAI_API_KEY"; URL = "https://api.x.ai/v1" },
        @{ Name = "Numes AI"; Key = "NUMES_API_KEY"; URL = "https://api.numes.ai/api/v1" },
        @{ Name = "Venice"; Key = "VENICE_API_KEY"; URL = "https://api.venice.ai/api/v1" },
        @{ Name = "Speko"; Key = "SPEKO_API_KEY"; URL = "https://router.speko.dev/v1" },
        @{ Name = "Abliteration"; Key = "ABLITERATION_API_KEY"; URL = "https://api.abliteration.ai/v1" },
        @{ Name = "Agnes"; Key = "AGNES_API_KEY"; URL = "https://apihub.agnes-ai.com/v1" }
    )
    
    $providerKeys = @{}
    
    foreach ($p in $providers) {
        Write-Host "  $($p.Name) API key (or Enter to skip): " -NoNewline
        $key = Read-Host -AsSecureString
        if ($key) {
            $plainKey = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($key))
            $providerKeys[$p.Key] = $plainKey
            Write-Success "$($p.Name) key saved"
        }
    }
    
    return $providerKeys
}

function Configure-Database {
    Write-Section "Database Configuration"
    Write-Host "  1) Local SQLite database (recommended for single-user)"
    Write-Host "  2) Supabase cloud database (requires API key)"
    Write-Host ""
    
    $choice = Read-Host "  Select option (1-2)"
    
    $dbType = "local"
    $supabaseURL = ""
    $supabaseKey = ""
    
    if ($choice -eq "2") {
        $dbType = "supabase"
        Write-Host -NoNewline "  Enter Supabase URL: "
        $supabaseURL = Read-Host
        Write-Host -NoNewline "   Enter Supabase API Key (hidden): "
        $supabaseKey = Read-Host -AsSecureString | ConvertTo-SecureString -AsPlainText -Force
        $supabaseKey = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($supabaseKey))
    }
    
    return @{ Type = $dbType; URL = $supabaseURL; Key = $supabaseKey }
}

function Configure-Network {
    Write-Section "Network Configuration"
    Write-Host "  1) No tunneling (local only)"
    Write-Host "  2) Tailscale (mesh VPN)"
    Write-Host "  3) Cloudflare Tunnel (reverse proxy)"
    Write-Host "  4) ngrok (HTTP/TCP tunnel)"
    Write-Host "  5) Opentunnel.xyz"
    Write-Host ""
    
    $choice = Read-Host "  Select option (1-5)"
    
    $networkType = "none"
    switch ($choice) {
        2 { $networkType = "tailscale" }
        3 { $networkType = "cloudflare" }
        4 { $networkType = "ngrok" }
        5 { $networkType = "opentunnel" }
    }
    
    return $networkType
}

function Configure-OperationMode {
    Write-Section "Operation Mode Selection"
    Write-Host ""
    Write-Host "  1) Slow (Quiet/Stealth) - Maximum stealth, minimal detection risk, slowest execution"
    Write-Host "  2) Medium (Quick/Careful) - Balanced speed and stealth, moderate detection risk"
    Write-Host "  3) Fast (Visible/Efficient) - Rapid execution, visible presence, higher detection risk"
    Write-Host "  4) Aggressive (Visible/Obvious) - Maximum speed, full visibility, highest detection risk"
    Write-Host ""
    
    $choice = Read-Host "  Select operation mode (1-4)"
    
    $modeMap = @{
        "1" = "slow"
        "2" = "medium"
        "3" = "fast"
        "4" = "aggressive"
    }
    
    $mode = $modeMap[$choice]
    if (-not $mode) {
        $mode = "medium"
        Write-Warning "Invalid selection. Defaulting to Medium mode."
    }
    
    return $mode
}

function Configure-Cron {
    Write-Section "Keepalive Configuration"
    Write-Host -NoNewline "  Enable cron job to keep instance awake? (y/n): "
    $choice = Read-Host
    
    return ($choice -eq "y" -or $choice -eq "Y")
}

function Configure-InternetExposure {
    Write-Section "Internet Exposure"
    Write-Host -NoNewline "  Expose HIVE to the internet? (y/n): "
    $choice = Read-Host
    
    $exposed = $false
    $tunnelURL = ""
    $tokenCode = ""
    
    if ($choice -eq "y" -or $choice -eq "Y") {
        $exposed = $true
        Write-Host -NoNewline "  Enter tunnel URL (or leave blank for auto): "
        $tunnelURL = Read-Host
        Write-Host -NoNewline "   Enter token code (for authentication): "
        $tokenCode = Read-Host -AsSecureString
        $tokenCode = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($tokenCode))
    }
    
    return @{ Exposed = $exposed; TunnelURL = $tunnelURL; TokenCode = $tokenCode }
}

function Write-Config {
    param(
        [hashtable]$System,
        [hashtable]$ProviderKeys,
        [hashtable]$Database,
        [string]$NetworkType,
        [string]$Mode,
        [bool]$CronEnabled,
        [hashtable]$InternetExposure
    )
    
    $config = @{
        schemaVersion = "1"
        type = "hive-config"
        version = "1.0.0"
        installed = $true
        setupComplete = $true
        setupDate = (Get-Date -Format "o")
        system = @{
            OS = $System.OS
            OSVersion = $System.OSVersion
            CPUCores = $System.CPUCores
            RAMGB = $System.RAMGB
            CPUArch = $System.CPUArch
            LocalIP = $System.LocalIP
            PublicIP = $System.PublicIP
            HasGPU = $System.HasGPU
            GPUName = $System.GPUName
        }
        database = @{
            Type = $Database.Type
            Provider = "supabase"
            URL = $Database.URL
            Key = $Database.Key
            LocalPath = "$env:USERPROFILE\.hive\data\hive.db"
            AutoCreate = $true
        }
        providers = @{}
        network = @{
            Type = $NetworkType
            Exposed = $InternetExposure.Exposed
            TunnelURL = $InternetExposure.TunnelURL
            TokenCode = $InternetExposure.TokenCode
            Tailscale = @{ Enabled = ($NetworkType -eq "tailscale") }
            CloudflareTunnel = @{ Enabled = ($NetworkType -eq "cloudflare") }
            Ngrok = @{ Enabled = ($NetworkType -eq "ngrok") }
            Opentunnel = @{ Enabled = ($NetworkType -eq "opentunnel") }
            Tor = @{ Enabled = $false }
        }
        operationModes = @{
            Default = $Mode
            Available = @("slow", "medium", "fast", "aggressive")
            RequireConsensusForChange = $true
            RequireConfirmationForAggressive = $true
            ModeChangeCooldown = 300
        }
        swarm = @{
            Topology = "hierarchical-mesh"
            Consensus = "byzantine"
            MaxWorkers = $System.CPUCores
            AutoShip = $true
        }
        cron = @{
            KeepAwake = $CronEnabled
            Schedule = "*/5 * * * *"
        }
    }
    
    # Add providers
    foreach ($key in $ProviderKeys.Keys) {
        $config.providers[$key] = @{ apiKey = $ProviderKeys[$key]; baseURL = "" }
    }
    
    $config | ConvertTo-Json -Depth 10 | Out-File -FilePath $HIVE_CONFIG -Encoding UTF8
    Write-Success "Configuration saved to $HIVE_CONFIG"
}

function Create-Directories {
    Write-Section "Creating Directory Structure"
    
    $dirs = @(
        $HIVE_HOME
        $HIVE_DATA
        $HIVE_LOG
        "$HIVE_DATA\memory"
        "$HIVE_DATA\skills"
        "$HIVE_DATA\agents"
        "$env:USERPROFILE\.hive\bin"
        "$env:USERPROFILE\.hive\plugins"
    )
    
    foreach ($dir in $dirs) {
        if (-not (Test-Path $dir)) {
            New-Item -ItemType Directory -Path $dir -Force | Out-Null
            Write-Success "Created: $dir"
        }
    }
}

function Create-KeepaliveScript {
    Write-Section "Creating Keepalive Script"
    
    $script = @"
#!/usr/bin/env pwsh
# HIVE Keepalive - Keeps instance awake and accessible
$config = "$env:USERPROFILE\.hive\config.json"

# Check if HIVE is running
if (-not (Get-Process hive -ErrorAction SilentlyContinue)) {
    Write-Host "$(Get-Date): HIVE not running, attempting to start..." | Out-File -FilePath "$env:USERPROFILE\.hive\logs\keepalive.log" -Append
    Start-Process -FilePath "$env:USERPROFILE\.hive\bin\hive.exe" -ArgumentList "server", "--config", "$config" -WindowStyle Hidden
}

# Check network connectivity
try {
    Invoke-RestMethod -Uri "https://api.ipify.org" -TimeoutSec 5 -ErrorAction Stop
} catch {
    Write-Host "$(Get-Date): Network connectivity issue detected" | Out-File -FilePath "$env:USERPROFILE\.hive\logs\keepalive.log" -Append
}

Write-Host "$(Get-Date): Keepalive check complete" | Out-File -FilePath "$env:USERPROFILE\.hive\logs\keepalive.log" -Append
"@
    
    $script | Out-File -FilePath "$env:USERPROFILE\.hive\bin\hive-keepalive.ps1" -Encoding UTF8
    Write-Success "Keepalive script created"
}

function Create-CronJob {
    param([bool]$Enabled)
    
    if (-not $Enabled) { return }
    
    Write-Section "Creating Cron Job"
    
    $cronContent = "*/5 * * * * $env:USERPROFILE\.hive\bin\hive-keepalive.ps1 -config $HIVE_CONFIG >> $env:USERPROFILE\.hive\logs\keepalive.log 2>&1"
    
    # On Windows, we use Task Scheduler instead of cron
    $taskName = "HIVEKeepalive"
    $taskDesc = "HIVE Keepalive - Keeps instance awake and accessible"
    $taskCommand = "$env:USERPROFILE\.hive\bin\hive-keepalive.ps1"
    $taskArgs = "-config $HIVE_CONFIG"
    
    try {
        # Delete existing task if exists
        Unregister-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
        
        # Create new task
        $action = New-ScheduledTaskAction -Execute $taskCommand -Argument $taskArgs
        $trigger = New-ScheduledTaskTrigger -Daily -At 12am -RepetitionInterval (New-TimeSpan -Minutes 5) -Duration (New-TimeSpan -Days 1)
        $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RunOnlyIfNetworkAvailable
        $principal = New-ScheduledTaskPrincipal -UserId (Get-CimInstance -ClassName Win32_ComputerSystem | Select-Object -ExpandProperty Name) -LogonType S4U -RunLevel Highest
        
        Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Description $taskDesc -ErrorAction Stop
        Write-Success "Scheduled task 'HIVEKeepalive' created (runs every 5 minutes)"
    } catch {
        Write-Warning "Could not create scheduled task: $($_.Exception.Message)"
        Write-Warning "You can manually create a scheduled task to run hive-keepalive.ps1 every 5 minutes"
    }
}

function Show-Summary {
    param(
        [hashtable]$System,
        [hashtable]$Database,
        [string]$NetworkType,
        [string]$Mode,
        [bool]$CronEnabled,
        [hashtable]$InternetExposure
    )
    
    Write-Host ""
    Write-Host "==============================================" -ForegroundColor Cyan
    Write-Host "  HIVE Setup Complete!" -ForegroundColor Green
    Write-Host "==============================================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "  Mode: $Mode" -ForegroundColor Green
    Write-Host "  Database: $($Database.Type)" -ForegroundColor Green
    Write-Host "  Network: $NetworkType" -ForegroundColor Green
    Write-Host "  Keepalive: $CronEnabled" -ForegroundColor Green
    Write-Host ""
    
    if ($InternetExposure.Exposed) {
        Write-Host "  Tunnel URL: $($InternetExposure.TunnelURL)" -ForegroundColor Green
        Write-Host "  Token Code: $($InternetExposure.TokenCode)" -ForegroundColor Green
        Write-Host ""
        Write-Host "  Access HIVE at: $($InternetExposure.TunnelURL)" -ForegroundColor Green
        Write-Host "  Use the token code for authentication on first login." -ForegroundColor Green
    }
    
    Write-Host ""
    Write-Host "Run 'hive server' to start HIVE."
    Write-Host "Run 'hive config' to modify settings later."
    Write-Host ""
}

# Main execution
try {
    Write-Header
    
    if ($SkipAll) {
        # Non-interactive mode - use defaults
        $system = @{ OS = "Windows"; OSVersion = "11"; CPUCores = 4; RAMGB = 16; CPUArch = "x64"; LocalIP = "0.0.0.0"; PublicIP = "0.0.0.0"; HasGPU = $false; GPUName = "None" }
        $providerKeys = @{}
        $database = @{ Type = "local"; URL = ""; Key = "" }
        $networkType = "none"
        $mode = "medium"
        $cronEnabled = $false
        $internetExposure = @{ Exposed = $false; TunnelURL = ""; TokenCode = "" }
    } else {
        $system = Detect-System
        $recommended = Get-RecommendedMode -RAMGB $system.RAMGB -CPUCores $system.CPUCores -HasGPU $system.HasGPU
        Write-Host "  $($recommended.Reason)" -ForegroundColor Green
        
        $providerKeys = Configure-AIProviders
        $database = Configure-Database
        $networkType = Configure-Network
        $mode = Configure-OperationMode
        $cronEnabled = Configure-Cron
        $internetExposure = Configure-InternetExposure
    }
    
    Create-Directories
    Write-Config -System $system -ProviderKeys $providerKeys -Database $database -NetworkType $networkType -Mode $mode -CronEnabled $cronEnabled -InternetExposure $internetExposure
    Create-Database -Database $database
    Create-Service
    Create-NetworkConfig
    Create-Keepalive
    
    if ($cronEnabled) {
        Create-CronJob -Enabled $true
    }
    
    Show-Summary -System $system -Database $database -NetworkType $networkType -Mode $mode -CronEnabled $cronEnabled -InternetExposure $internetExposure
    
} catch {
    Write-Error "Setup failed: $($_.Exception.Message)"
    exit 1
}