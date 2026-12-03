// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {Script, console2} from "forge-std/Script.sol";
import {AuditorRegistry} from "../src/AuditorRegistry.sol";

/// @notice Points the AuditorRegistry at the TxChannel contract.
/// @dev Reads AUDITOR_REGISTRY_ADDR and TX_CHANNEL_ADDR from the environment.
/// Broadcast with the AuditorRegistry owner key, e.g. --private-key "$PRIVATE_KEY".
contract SetTxChannel is Script {
    function run() external {
        address auditorRegistryAddr = vm.envAddress("AUDITOR_REGISTRY_ADDR");
        address txChannelAddr = vm.envAddress("TX_CHANNEL_ADDR");

        AuditorRegistry registry = AuditorRegistry(auditorRegistryAddr);
        address current = registry.txChannel();

        if (current == txChannelAddr) {
            console2.log("AuditorRegistry already points to TxChannel:", txChannelAddr);
            return;
        }

        console2.log("AuditorRegistry.txChannel (before):", current);
        console2.log("AuditorRegistry.txChannel (after): ", txChannelAddr);

        vm.startBroadcast();
        registry.setTxChannel(txChannelAddr);
        vm.stopBroadcast();
    }
}
