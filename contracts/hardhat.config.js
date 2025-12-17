require("@nomicfoundation/hardhat-toolbox")

module.exports = {
  solidity: "0.8.28",
  networks: {
    saigon: {
      chainId: 2021,
      url: "https://saigon-testnet.roninchain.com/rpc",
      type: "http",
      accounts: [vars.get("DEPLOY_ACCOUNT")] 
    },
  }
};
