# oc-sla OpenShift Client Plugin

`oc-sla` is a custom plugin for the OpenShift client (`oc`) that adds a new command `sla` with a subcommand `world`. When executed, it will print "Hello World" to the console.

## Installation

To install the `oc-sla` plugin, follow these steps:

1. Clone the repository:
   ```
   git clone <repository-url>
   cd oc-sla
   ```

2. Build the plugin:
   ```
   go build -o oc-sla main.go
   ```

3. Move the binary to a directory in your PATH:
   ```
   mv oc-sla /usr/local/bin/
   ```

## Usage

Once installed, you can use the plugin with the following command:

```
oc sla world
```

This will output:

```
Hello World
```

## Contributing

Feel free to submit issues or pull requests to improve the `oc-sla` plugin.