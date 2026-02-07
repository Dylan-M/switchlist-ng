# Troubleshooting Guide - SwitchList NG

This guide covers common issues and solutions.

## Table of Contents

1. [Installation Issues](#installation-issues)
2. [Startup and Launch](#startup-and-launch)
3. [Runtime Errors](#runtime-errors)
4. [Data and Layout Issues](#data-and-layout-issues)
5. [Assignment Algorithm Issues](#assignment-algorithm-issues)
6. [Report Generation](#report-generation)
7. [Export and Import](#export-and-import)
8. [Performance Issues](#performance-issues)
9. [Display and UI Issues](#display-and-ui-issues)
10. [Getting Additional Help](#getting-additional-help)

---

## Installation Issues

### "File not found" or "Cannot locate installation"

**Windows:**
- Verify installation path exists: `C:\Program Files\SwitchList NG`
- Reinstall to default location
- Check disk space (needs 500 MB)

**macOS:**
- Verify Applications folder contains `SwitchList NG.app`
- Try: `open /Applications/SwitchList\ NG.app`

**Linux:**
- Verify binary location: `which switchlist-ng`
- Ensure /usr/local/bin is in PATH: `echo $PATH`

### "Permission denied" error

**Linux/macOS:**
```bash
# Make binary executable
chmod +x /path/to/switchlist-ng

# Or reinstall with proper permissions
sudo chown -R $USER:$USER ~/.switchlist-ng/
```

**Windows:**
- Run installer as Administrator
- Right-click app → Properties → Run as Administrator

### "Corrupted or incomplete installation"

**All platforms:**
1. Uninstall completely (see [INSTALLATION.md](./INSTALLATION.md))
2. Delete any remaining data: 
   - Windows: `%APPDATA%\SwitchList NG\`
   - macOS: `~/Library/Application Support/SwitchList NG/`
   - Linux: `~/.switchlist-ng/`
3. Restart computer
4. Reinstall fresh

### Missing library errors

**Linux - "libGL.so.1: cannot open shared object file"**
```bash
# Ubuntu/Debian
sudo apt install libgl1-mesa-glx libx11-6

# Fedora
sudo dnf install libGL libX11
```

**Linux - "libXxf86vm.so.1: cannot open shared object file"**
```bash
# Ubuntu/Debian
sudo apt install libxxf86vm1

# Fedora
sudo dnf install libXxf86vm
```

---

## Startup and Launch

### Application won't start (no error message)

1. Check system resources:
   - Ensure at least 2 GB free RAM
   - Close other applications

2. Check configuration:
   ```bash
   # Check for config errors
   cat ~/.switchlist-ng/config.yml
   ```

3. Try verbose logging:
   ```bash
   RUST_LOG=debug switchlist-ng
   ```

4. Check system logs:
   - **Windows**: Event Viewer → Windows Logs → Application
   - **macOS**: Console.app → filter "switchlist"
   - **Linux**: `journalctl -u switchlist-ng` or `dmesg`

### "Address already in use" error

Port 8080 is already occupied by another application.

**Solution 1: Change port**
```bash
# Edit config
~/.switchlist-ng/config.yml

# Change:
server:
  port: 8081  # Use different port
```

**Solution 2: Find and stop conflicting application**
```bash
# Find process using port 8080
# Linux/macOS:
lsof -i :8080

# Kill the process (replace PID)
kill -9 <PID>
```

### "Database locked" error

Another instance of SwitchList NG is running.

**Solution:**
- Close all instances
- Wait 10 seconds
- Restart

Or reset the lock:
```bash
# Remove lock file
rm ~/.switchlist-ng/layouts.db-lock

# Restart application
```

### Application crashes on startup with stack trace

1. Note the error message
2. Check if you have the latest version:
   ```bash
   switchlist-ng --version
   ```
3. Update if needed (see [INSTALLATION.md](./INSTALLATION.md))
4. Clear cache:
   ```bash
   rm -rf ~/.switchlist-ng/cache/
   ```
5. If error persists, report at: https://github.com/Dylan-M/switchlist-ng/issues

---

## Runtime Errors

### "Failed to load layout"

**Cause**: Layout file may be corrupted or inaccessible.

**Solution:**
1. Try accessing a different layout
2. Export and re-import the problematic layout
3. If persists, restore from backup:
   ```bash
   # Check backup location
   ls -la ~/.switchlist-ng/backups/
   ```

### "Database error: UNIQUE constraint failed"

**Cause**: Duplicate record (e.g., same road number car)

**Solution:**
1. In the UI, find and delete the duplicate
2. Or via command line (if using CLI tools):
   ```bash
   # Run integrity check
   switchlist-ng --check-integrity
   ```

### "Invalid configuration"

**Cause**: config.yml has syntax errors

**Solution:**
1. Check YAML syntax:
   ```bash
   cat ~/.switchlist-ng/config.yml
   ```
2. Fix indentation (YAML requires proper spacing)
3. Restore default config:
   ```bash
   rm ~/.switchlist-ng/config.yml
   # Restart - default will be created
   ```

---

## Data and Layout Issues

### Layouts disappear after restart

**Cause**: Database not being saved properly

**Solution:**
1. Check database file exists:
   ```bash
   ls -la ~/.switchlist-ng/layouts.db
   ```
2. Verify disk space:
   ```bash
   df ~/.switchlist-ng/
   ```
3. Check permissions:
   ```bash
   chmod 600 ~/.switchlist-ng/layouts.db
   ```

### Cannot create new layout

**Error message**: "Failed to create layout"

**Cause**: Database permissions or corruption

**Solution:**
1. Verify write permissions:
   ```bash
   touch ~/.switchlist-ng/test.txt
   rm ~/.switchlist-ng/test.txt
   ```
2. If no write access:
   ```bash
   chmod -R 755 ~/.switchlist-ng/
   ```
3. If still failing, backup and reset:
   ```bash
   cp -r ~/.switchlist-ng ~/.switchlist-ng.backup
   rm ~/.switchlist-ng/layouts.db
   # Restart - new database will be created
   ```

### Lost recent changes

**Cause**: Application crashed or didn't save

**Solution:**
1. Check backup directory:
   ```bash
   ls -la ~/.switchlist-ng/backups/
   ```
2. Restore from backup:
   - Locate backup file (most recent date)
   - Import via **File → Import**
   - Select the backup file
   - Click **Import**

3. To prevent future data loss:
   - Export regularly: **File → Export**
   - Enable auto-backup in config:
     ```yaml
     backup:
       enabled: true
       interval_hours: 1
     ```

### Cannot modify layout

**Cause**: Layout might be locked or opened in another instance

**Solution:**
1. Close all instances of SwitchList NG
2. Check for lock files:
   ```bash
   ls -la ~/.switchlist-ng/*.lock
   rm ~/.switchlist-ng/*.lock
   ```
3. Restart application

---

## Assignment Algorithm Issues

### Assignment produces no results

**Cause**: Trains cannot reach industries with current constraints

**Solution:**
1. **Check train routes:**
   - Verify each train has stops connecting to industries
   - Industries must be reachable via train stops

2. **Check industry locations:**
   - Industry location must be in a train's stops
   - Add more places and train stops if needed

3. **Review constraints:**
   - Train capacities might be exceeded
   - Industry siding lengths might be too small
   - Try relaxing constraints temporarily

**Debug steps:**
```bash
# Enable trace logging for algorithms
export RUST_LOG=switchlist_ng::algorithms=trace
switchlist-ng

# Or check logs:
tail -f ~/.switchlist-ng/switchlist.log
```

### Assignment seems incorrect or unrealistic

**Common issues:**

1. **Cars spotting far from home:**
   - Check home division configuration
   - Verify car types match industry requirements
   - Review train routes

2. **Industries not receiving cars:**
   - Confirm industry location is reachable
   - Check accepted car types match available cars
   - Verify car inventory is sufficient

3. **Too many cars on one train:**
   - Reduce monthly car demand
   - Increase train capacity limits
   - Add more trains to distribute load

**Solution:**
1. Review assignment results carefully
2. Adjust constraints (siding length, train capacity)
3. Re-run assignment
4. Repeat until results are realistic

### Assignment takes too long

**Cause**: Large layout with many trains/cars/industries

**Solution:**
1. **Optimize layout:**
   - Consolidate unnecessary trains
   - Reduce number of industries
   - Use simpler train routes (fewer stops)

2. **Increase system resources:**
   - Close other applications
   - Allocate more RAM if possible

2. **Check for bottlenecks:**
   - Complex train routing creates delays
   - Many simultaneous assignments slow processing
   - Batch assignments if possible

---

## Report Generation

### "Failed to generate report"

**Cause**: No completed assignment or data issues

**Solution:**
1. Run an assignment first: **Assign Cars to Trains**
2. If assignment fails, see "Assignment Algorithm Issues"
3. Verify you have:
   - At least one train
   - At least one car
   - At least one industry

### Report output is blank or incomplete

**Cause**: Layout data is incomplete

**Solution:**
1. Ensure layout has:
   - Valid trains with proper stops
   - Cars with complete information
   - Industries with valid locations
2. Run assignment again
3. Generate report

### PDF export fails

**Cause**: PDF generation is unavailable or configuration issue

**Solution:**
1. Try generating as HTML instead
2. Manually convert HTML to PDF:
   - Open HTML in browser
   - Print → Save as PDF

3. Or use command-line tools:
   ```bash
   # Using wkhtmltopdf
   wkhtmltopdf report.html report.pdf
   ```

### Report formatting looks wrong

**Cause**: Different display settings or font issues

**Solution:**
1. Try different export format:
   - Text: Direct copy/paste
   - CSV: Open in Excel/Sheets
   - HTML: View in web browser
   - PDF: Use PDF viewer

2. For printing:
   - Ensure report is in text format (80 chars/line)
   - Use monospace font
   - Landscape orientation for better fit

---

## Export and Import

### "Failed to export layout"

**Cause**: Disk space, permissions, or encoding issues

**Solution:**
1. Check disk space:
   ```bash
   df -h
   ```
2. Verify write permissions:
   ```bash
   touch ~/test.txt && rm ~/test.txt
   ```
3. Try different export format (compressed vs. plain YAML)
4. Try exporting to different location

### "Failed to import layout"

**Error: "Invalid file format"**
- File may be corrupted
- Try exporting from original application again
- Ensure file extension is `.yml` or `.yml.gz`

**Error: "Conflict detected"**
- Entities already exist in target layout
- Choose conflict resolution mode:
  - **Merge**: Add new, keep existing
  - **Replace**: Overwrite matching entities
  - **Skip**: Ignore conflicts

**Error: "Permission denied"**
- Check user has read access to file:
  ```bash
  ls -la ~/layout-export.yml
  chmod 644 ~/layout-export.yml
  ```

### Export file is very large

**Cause**: Layout with many entities

**Solution:**
1. Use compression when exporting:
   - Export → Check "Compress with gzip"
   - File will be `.yml.gz` instead of `.yml`

2. Or export subset:
   - Select specific trains/cars only
   - Reduce historical data before export

### Cannot import from macOS SwitchList

**Status**: Core Data import support planned for Phase 13

**Workaround:**
1. Manually recreate layout in SwitchList NG
2. Or export from macOS app (if available) and import as YAML

---

## Performance Issues

### Application is slow or unresponsive

**Cause**: Large dataset or insufficient resources

**Solution:**
1. **Free up resources:**
   ```bash
   # Close other applications
   # Especially memory-heavy apps (browsers, IDEs)
   ```

2. **Check system resources:**
   - Windows: Ctrl+Shift+Esc → Task Manager
   - macOS: Cmd+Space → Activity Monitor
   - Linux: `top` or `htop`

3. **Optimize layout:**
   - Archive old layouts (export and delete)
   - Reduce trains/cars/industries if possible
   - Simplify train routes (fewer stops)

### Memory usage keeps growing

**Cause**: Memory leak in application

**Solution:**
1. Restart application:
   ```bash
   # Kill all instances
   killall switchlist-ng

   # Wait 5 seconds
   sleep 5

   # Restart
   switchlist-ng
   ```

2. Clear cache:
   ```bash
   rm -rf ~/.switchlist-ng/cache/
   ```

3. If persists, report at: https://github.com/Dylan-M/switchlist-ng/issues

### UI is laggy or stutters

**Cause**: Graphics rendering issue

**Solution:**
1. Check GPU drivers:
   - Windows: Device Manager → Display adapters
   - macOS: System Preferences → Displays
   - Linux: `glxinfo` to verify OpenGL

2. Reduce UI complexity:
   - Close unnecessary panels
   - Use text view instead of detailed tables
   - Reduce animation settings if available

3. Update graphics drivers:
   - Windows: GPU manufacturer's website
   - macOS: System Updates
   - Linux: Distribution package manager

---

## Display and UI Issues

### Application window won't open

**Cause**: Display server not available (Linux)

**Solution:**
```bash
# Check display
echo $DISPLAY

# If empty, set display
export DISPLAY=:0
switchlist-ng

# Or use Xvfb for headless
Xvfb :99 -screen 0 1024x768x24 &
export DISPLAY=:99
switchlist-ng
```

### Text is too small (high DPI displays)

**Cause**: UI scaling not adjusted for display

**Solution:**
1. **Windows**: Right-click app → Properties → Compatibility → Change high DPI settings
2. **Linux**: Set scaling:
   ```bash
   export QT_SCALE_FACTOR=2
   switchlist-ng
   ```
3. **macOS**: System Preferences → Displays → Scaled (try "More Space")

### UI elements are garbled or misaligned

**Cause**: Rendering issue, often on Linux

**Solution:**
1. Try different rendering backend:
   ```bash
   export LIBGL_ALWAYS_INDIRECT=1
   switchlist-ng
   ```

2. Update graphics drivers

3. Report with screenshot at: https://github.com/Dylan-M/switchlist-ng/issues

### Dark mode / Light mode issues

**Cause**: Theme not properly detected

**Solution:**
1. **macOS**: System Preferences → General → Appearance
2. **Linux**: Set via environment or config:
   ```yaml
   ui:
     theme: "dark"  # or "light"
   ```
3. **Windows**: Settings → Personalization → Colors

---

## Getting Additional Help

### Accessing Logs

**View application logs:**
```bash
# Linux/macOS
tail -f ~/.switchlist-ng/switchlist.log

# Windows
type %APPDATA%\SwitchList NG\switchlist.log
```

**Enable debug logging:**
```bash
export RUST_LOG=debug
switchlist-ng
```

### Checking Version

```bash
switchlist-ng --version
```

### Collecting Debug Information

For reporting issues, gather:
1. Application version: `switchlist-ng --version`
2. Operating system and version
3. Detailed error message
4. Recent logs from `~/.switchlist-ng/switchlist.log`
5. Steps to reproduce the issue

### Reporting Issues

1. Check existing issues: https://github.com/Dylan-M/switchlist-ng/issues
2. Create new issue with:
   - Clear title
   - System information
   - Steps to reproduce
   - Expected vs. actual behavior
   - Logs and screenshots if applicable

### Getting Help

- **Documentation**: https://github.com/Dylan-M/switchlist-ng/docs
- **User Guide**: See [USER_GUIDE.md](./USER_GUIDE.md)
- **Installation**: See [INSTALLATION.md](./INSTALLATION.md)
- **Discussions**: https://github.com/Dylan-M/switchlist-ng/discussions

---

**Version**: v0.0.1-alpha  
**Last Updated**: February 7, 2026
