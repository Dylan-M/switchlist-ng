# SwitchList NG - User Guide

Welcome to SwitchList NG, a modern, cross-platform application for managing model railroad layouts and car assignments.

## Table of Contents

1. [Getting Started](#getting-started)
2. [Core Concepts](#core-concepts)
3. [Main Features](#main-features)
4. [Working with Layouts](#working-with-layouts)
5. [Managing Trains](#managing-trains)
6. [Managing Cars](#managing-cars)
7. [Managing Industries](#managing-industries)
8. [Generating Reports](#generating-reports)
9. [Exporting and Importing Data](#exporting-and-importing-data)
10. [Tips and Best Practices](#tips-and-best-practices)

## Getting Started

### First Launch

When you launch SwitchList NG for the first time, you'll see an empty dashboard. The first step is to create a new layout that represents your model railroad.

1. Click **"Create Layout"** on the Layouts page
2. Enter a name for your layout (e.g., "My HO Scale Railroad")
3. Optionally add a description
4. Click **Save**

Your layout is now created and ready for configuration!

### Dashboard Overview

The Dashboard provides a quick overview of your layout:
- **Total Trains**: Number of trains in your layout
- **Total Cars**: Number of cars available
- **Total Industries**: Number of industries/customers
- **Active Sessions**: Number of active work sessions

## Core Concepts

### Layouts

A **Layout** is the container for your entire model railroad operation. It includes all trains, cars, industries, and places.

**Key attributes:**
- **Name**: Display name for the layout
- **Description**: Optional notes about the layout
- **Created Date**: When the layout was created
- **Last Modified**: When the layout was last changed

### Places (Stations/Terminals)

**Places** represent stations, terminals, and towns where trains stop and cars are exchanged.

**Key attributes:**
- **Name**: City or station name
- **Division**: Optional railroad division or region

### Trains

**Trains** are the core operating units. Each train has a route, can carry a specific number of cars, and operates between defined places.

**Key attributes:**
- **Name**: Train identification (e.g., "Local 1")
- **Type**: Train classification (Local, Express, Manifest, etc.)
- **Stops**: Ordered list of places the train visits
- **Car Limit**: Maximum number of cars the train can carry
- **Home Division**: Operating division

### Cars

**Cars** are individual railway vehicles. Each car has an owner, type, capacity, and home division.

**Key attributes:**
- **Road Number**: Unique identifier (e.g., "SP 1234")
- **Type**: Car type (Box, Tank, Gondola, Flat, etc.)
- **Owner**: Railroad or leasing company
- **Capacity**: Load capacity in tons
- **Home Division**: Where the car is home-based

### Industries

**Industries** are customers or destinations where cars are spotted (placed for loading/unloading).

**Key attributes:**
- **Name**: Industry name
- **Location**: Which place the industry is in
- **Siding Length**: Maximum number of cars that can be spotted
- **Car Types**: What types of cars the industry accepts
- **Monthly Cars**: How many loaded cars per month

### Cargos (Loads)

**Cargos** represent commodities to be moved. Each cargo specifies a source, destination, commodity type, and required car type.

**Key attributes:**
- **Name**: Commodity description
- **Source**: Place where cargo originates
- **Destination**: Where cargo is headed
- **Car Type Required**: What type of car the cargo needs
- **Cars Per Month**: Volume of this cargo type

## Main Features

### Automatic Car Assignment

SwitchList NG's core algorithm automatically assigns cars to trains and spots cars at industries.

**How it works:**
1. Define your train routes and car inventory
2. Specify industry demands and locations
3. Click **Assign Cars to Trains**
4. The system calculates optimal assignments considering:
   - Train capacity constraints
   - Car type requirements
   - Industry siding length limits
   - Distance and routing efficiency

### Report Generation

Generate detailed operational reports:

- **Switch Lists** (Conductor's Wheel Reports): What each train carries and where cars go
- **Car Reports**: Detailed inventory and assignment tracking
- **Industry Reports**: Spotting instructions and industry operations
- **Yard Reports**: Complex multi-industry operations

Reports are available in multiple formats: Text (print-ready), CSV (spreadsheet), JSON (data), HTML (web view), and PDF (printable).

### Data Export/Import

Export your layout configuration for backup or sharing:

1. Go to **File → Export Layout**
2. Choose format (YAML or compressed)
3. Save the file
4. Share with others or archive

Import existing layouts:

1. Go to **File → Import Layout**
2. Select a previously exported file
3. Choose conflict resolution (merge, replace, or skip)
4. Click **Import**

### Observability and Tracing

SwitchList NG includes built-in observability for production deployments:

- **Structured Logging**: JSON-formatted logs with trace IDs
- **Distributed Tracing**: End-to-end request tracing with OpenTelemetry
- **Prometheus Metrics**: Performance metrics and operation counters
- **Health Endpoints**: Real-time service health status

See the [Production Runbook](./PRODUCTION_RUNBOOK.md) for configuration details.

## Working with Layouts

### Creating a Layout

1. Click **Layouts** in the sidebar
2. Click **Create New Layout**
3. Fill in the details:
   - **Name** (required): e.g., "Western Division Main Line"
   - **Description** (optional): e.g., "HO scale, 20 ft x 8 ft benchwork"
4. Click **Save**

### Editing a Layout

1. Find the layout in the list
2. Click the **Edit** button
3. Modify the details
4. Click **Save**

### Deleting a Layout

1. Find the layout in the list
2. Click the **Delete** button
3. Confirm the deletion

**Note:** Deleting a layout also deletes all associated trains, cars, industries, and cargos.

## Managing Trains

### Creating a Train

1. Select a layout
2. Click the **Trains** tab
3. Click **Create New Train**
4. Fill in:
   - **Name**: e.g., "Local 1" or "Express #42"
   - **Type**: Local, Express, Manifest, etc.
   - **Stops**: Click to add places the train visits (in order)
   - **Max Car Length**: How many cars this train can carry
   - **Home Division**: Operating division
5. Click **Save**

### Adding Train Stops

When creating or editing a train, you specify its route:

1. Click **Add Stop**
2. Select a place from the dropdown
3. Stops are processed in order (top to bottom)
4. Use arrow buttons to reorder stops if needed

### Editing a Train

1. Find the train in the list
2. Click **Edit**
3. Modify details and stops
4. Click **Save**

### Deleting a Train

1. Find the train in the list
2. Click **Delete**
3. Confirm deletion

## Managing Cars

### Creating a Car

1. Select a layout
2. Click the **Cars** tab
3. Click **Create New Car**
4. Fill in:
   - **Road Number**: e.g., "SP 1234" or "ATSF 5678"
   - **Type**: Box, Tank, Gondola, Flat, etc.
   - **Owner**: Owning railroad or company
   - **Capacity (tons)**: Loading capacity
   - **Home Division**: Where the car is based
5. Click **Save**

### Car Types

Common car types include:
- **Box**: General merchandise
- **Tank**: Liquids and gasses
- **Gondola**: Open-top, typically ore or coal
- **Flat**: Heavy equipment and machinery
- **Refrigerator**: Perishable goods
- **Autorack**: Vehicles
- **Hopper**: Grain and bulk commodities

### Editing and Deleting Cars

Similar to trains:
1. Find the car in the list
2. Click **Edit** or **Delete**
3. Make changes or confirm deletion
4. Click **Save**

## Managing Industries

### Creating an Industry

1. Select a layout
2. Click the **Industries** tab
3. Click **Create New Industry**
4. Fill in:
   - **Name**: e.g., "Alpine Lumber Mill"
   - **Location**: Which place it's located in
   - **Siding Length**: How many cars can be spotted there
   - **Accepted Car Types**: Which types this industry accepts
   - **Monthly Cars**: Target number of loaded cars per month
5. Click **Save**

### Industry Setup

Well-configured industries lead to better car assignments:

- **Siding Length**: Be realistic about how many cars can fit
- **Accepted Car Types**: Specify only the types actually needed
- **Monthly Volume**: Should match your car inventory

### Editing and Deleting Industries

1. Find the industry in the list
2. Click **Edit** or **Delete**
3. Make changes or confirm deletion
4. Click **Save**

## Generating Reports

### Running an Assignment

Before generating operational reports, you must run an assignment:

1. Go to the layout dashboard
2. Click **Assign Cars to Trains**
3. Review the assignment results
4. If satisfied, click **Confirm**

### Creating Reports

After an assignment:

1. Click **Generate Report**
2. Choose report type:
   - **Switch List**: Conductor's instructions
   - **Car Report**: Detailed car movements
   - **Industry Report**: Spotting instructions
   - **Yard Report**: Complex operations
3. Choose format (Text, CSV, JSON, HTML, PDF)
4. Click **Generate**

### Report Formats

- **Text**: Monospace, print-ready (80 columns)
- **CSV**: Excel/spreadsheet format
- **JSON**: Structured data for integration
- **HTML**: Web display with styling
- **PDF**: Professional print or archival format

### Viewing and Printing

- Text and CSV: View in editor, copy/paste
- HTML: View in web browser, use browser print
- PDF: View in PDF reader, native print support

## Exporting and Importing Data

### Exporting a Layout

Exports create portable files for backup or sharing:

1. Go to **File → Export**
2. Select the layout to export
3. Choose format options:
   - **Full Layout**: All data
   - **Partial Export**: Specific trains/cars only
   - **Compression**: Compress with gzip
4. Click **Export**
5. Save the file

**Export File Contents:**
```yaml
version: "1.0"
timestamp: "2026-02-07T..."
layout_id: "layout-123"
layout_name: "My Layout"
trains: [...]
cars: [...]
industries: [...]
places: [...]
cargos: [...]
```

### Importing a Layout

Import previously exported layouts:

1. Go to **File → Import**
2. Select a layout file (.yml or .yml.gz)
3. Choose conflict resolution:
   - **Merge**: Add new entities, keep existing
   - **Replace**: Replace matching entities
   - **Skip**: Skip conflicting entities
4. Click **Import**
5. Review import summary

### Migrating from macOS SwitchList

If you have existing data from the macOS SwitchList app:

1. Export your layout from the macOS app (if supported)
2. Use **File → Import → macOS Core Data** (planned for Phase 13)
3. The import wizard will guide you through mapping data
4. Review and confirm the import

## Tips and Best Practices

### Layout Design

- **Start Small**: Begin with 3-5 trains and 5-10 cars
- **Realistic Constraints**: Set train capacities and siding lengths realistically
- **Clear Names**: Use descriptive names for trains, cars, and industries
- **Document Stops**: Include all realistic stops on train routes

### Car Inventory

- **Match Real Equipment**: Use actual road numbers and types from your reference material
- **Group by Owner**: Organize by railroad or leasing company
- **Set Realistic Capacities**: Use actual car capacities from technical manuals

### Industry Setup

- **Diverse Commodities**: Have several different cargo types
- **Realistic Siding Lengths**: Don't over-extend sidings
- **Appropriate Car Types**: Ensure cars and industries match
- **Regular Demands**: Set monthly volumes that challenge but don't overwhelm

### Operations

- **Run Assignments Regularly**: Test the algorithm periodically
- **Review Results**: Check if assignments make operational sense
- **Adjust as Needed**: Modify constraints and re-run if needed
- **Generate Reports**: Use reports for daily operations

### Backup and Export

- **Regular Exports**: Export your layout weekly or after major changes
- **Version Control**: Keep exports with dates (e.g., "layout-20260207.yml")
- **Cloud Storage**: Consider storing exports in cloud storage
- **Share Layouts**: Export to share with other operators

### Performance

- **Reasonable Sizes**: 10-30 trains, 30-100 cars, 10-20 industries work well
- **Optimize Routes**: Fewer train stops = faster assignments
- **Batch Operations**: Handle large changes in one session

### Troubleshooting

If assignments seem incorrect:

1. Check train stops are in logical order
2. Verify industry siding lengths are realistic
3. Confirm car types match industry requirements
4. Review load volumes vs. car availability
5. Check for isolated industries (unreachable by any train)

For other issues, see the [Troubleshooting Guide](./TROUBLESHOOTING.md).

## Getting Help

- **Troubleshooting Guide**: [TROUBLESHOOTING.md](./TROUBLESHOOTING.md)
- **Installation Help**: [INSTALLATION.md](./INSTALLATION.md)
- **Developer Docs**: [DEVELOPER.md](./DEVELOPER.md)
- **GitHub Issues**: https://github.com/Dylan-M/switchlist-ng/issues
- **Discussions**: https://github.com/Dylan-M/switchlist-ng/discussions

---

**Current Version**: v0.0.1-alpha (Early Access)

**Last Updated**: February 7, 2026
