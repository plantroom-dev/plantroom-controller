# Plantroom Controller

Plantroom Controller is a deterministic building-automation controller software. It provides the middle road between home automation and industrial automation. Home Assistant is great for controlling lights and other smart devices over the house and PLCs are great for industrial automation. But if you need to control physical ports at home, if you have to talk to something over Modbus or if you need a PID control loop, Home Assistant is not really made for that, and PLC ecosystems are expensive, closed and archaic for hobbyists. Plantroom Controller is the middle road: open-source, modern, and supports affordable and reliable low-level building automation.

(TODO: screenshot about dashboard)

Install it on a Raspberry Pi or other SBC/mini-PC, connect your devices and start automating. Plantroom Controller can be used with Modbus IO modules, it can read and control GPIO ports or it can integrate with smart devices through MQTT and HTTP. (TODO: Link to recommended hardwares)

(TODO: screenshot about hardware setup)

It's not flow-based like Node-RED or event-driven like Home Assistant, it's declarative. You define what's the intended state of your ports as expressions and the controller will update it whenever the inputs change. It's more similar to function-block diagrams like PLCs or Loxone have, but the expression system makes the diagrams cleaner. This approach makes it easier to create complex automations in a readable way.

(TODO: screenshot about automation)

The controller can be used as a standalone service, it can be integrated into Home Assistant or it can be used as part of the broader Plantroom platform. Plantroom is an open-source platform which provides a compact and highly reliable OS image for Raspberry Pi with remote access and central management capabilities. (TODO: link to documentation)

(TODO: diagram about platform)

Features:
- Runs on any SBC, PC, VM or container. Binaries are statically linked. Built for Windows and Linux.
- Supports standard building-automations protocols, like MQTT, BACnet or Modbus. Zigbee is supported through Zigbee2MQTT.
- The IDE is browser-based and served directly from the controller.
- Automations are defined in YAML: human-readable, versioned, reviewable, comparable, AI-friendly.
- Template support: parameterized definitions for common and reusable automations.
- History: Check the state of any value or port at any point in time. Chart the values to analyze and debug automations.
- Graph view: Explore and navigate objects and their relationships visually on a dynamically generated graph.
- AI-native: Use the MCP server and ask your coding agent to create, debug or update your automations.

(TODO: feature screenshots and documentation)

## Development

This project uses Rust, Node.js, npm and Make. The Makefile provides the following targets for a quick start:

- `make` builds the backend and frontend.
- `make test` runs the Rust unit tests.
- `make run` builds everything and runs the controller. The full application will be available at http://localhost:5000. It runs `npm ci` and rebuilds the frontend if a source file has changed since the last time.
- `make vite` starts the Vite dev server at http://localhost:3000 with hot-reload. It runs `npm ci` if necessary, but it doesn't start the backend. You have to run `make run` separately for that.
- `make release` builds a statically linked release build with the frontend embedded.

In VS Code there are two launch configurations. **Debug Rust** starts the Vite dev server, launches the Rust debugger (requires [CodeLLDB](https://marketplace.visualstudio.com/items?itemName=vadimcn.vscode-lldb)) and opens http://localhost:3000 in the browser with hot-reload. **Debug Chrome** can be used when you have to debug the JS code. It also starts the Vite dev server if needed, but it doesn't start the backend.
