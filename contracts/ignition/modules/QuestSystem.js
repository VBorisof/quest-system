const { buildModule } = require("@nomicfoundation/hardhat-ignition/modules");

const QuestSystemModule = buildModule("QuestSystemModule", (m) => {
  const questSystem = m.contract("QuestSystem");
  return { questSystem };
});

module.exports = QuestSystemModule;
