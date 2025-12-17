// SPDX-License-Identifier: MIT

pragma solidity >= 0.8.0;

contract Ownable {
  address public owner;

  constructor() {
    owner = msg.sender;
  }

  modifier onlyOwner() {
    require(msg.sender == owner, "Ownable::Caller is not the owner");
    _;
  }
}

contract QuestSystem is Ownable {
  mapping(address => uint256) public questPoints;

  event PointsGranted(address indexed user, uint256 amount, string questId);

  function grantPoints(address user, uint256 amount, string calldata questId)
    external
    onlyOwner
  {
    questPoints[user] += amount;
    emit PointsGranted(user, amount, questId);
  }
}
