// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Script, console2} from "forge-std/Script.sol";
import {AgentRegistry} from "../src/AgentRegistry.sol";

/// @notice Authorizes a TxChannel to call AgentRegistry.slashtrustscore().
/// @dev Reads AGENT_REGISTRY_ADDR and TX_CHANNEL_ADDR from the environment.
/// Broadcast with the AgentRegistry owner key, e.g. --private-key "$PRIVATE_KEY".
contract SetSlashRegistry is Script {
    function run() external {
        address agentRegistryAddr = vm.envAddress("AGENT_REGISTRY_ADDR");
        address txChannelAddr = vm.envAddress("TX_CHANNEL_ADDR");

        AgentRegistry registry = AgentRegistry(agentRegistryAddr);
        address current = registry.slashRegistry();

        if (current == txChannelAddr) {
            console2.log("AgentRegistry.slashRegistry already points to TxChannel:", txChannelAddr);
            return;
        }

        console2.log("AgentRegistry.slashRegistry (before):", current);
        console2.log("AgentRegistry.slashRegistry (after): ", txChannelAddr);

        vm.startBroadcast();
        registry.setSlashRegistry(txChannelAddr);
        vm.stopBroadcast();
    }
}
