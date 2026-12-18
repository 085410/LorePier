App({
  onLaunch() {
    const settings = wx.getStorageSync("lorepier_settings");
    if (!settings) {
      wx.setStorageSync("lorepier_settings", {
        baseUrl: "http://localhost:8080",
        apiKey: "",
        selectedKnowledgeBaseId: "",
        locale: "zh"
      });
    }
  }
});
