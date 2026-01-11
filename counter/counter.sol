// SPDX-License-Identifier: MIT 
pragma solidity ^0.8;

contract MyCounter {
    uint256 public count;

    function increaseCount() public returns(uint256) {
        count++;

        return count;
    }
}