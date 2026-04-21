chrome.devtools.panels.create("SparkEven", "image/icon.png", "dev_panel.html", () => {
    console.log("user switched to this panel");
  });
  
  // 创建slider
  chrome.devtools.panels.elements.createSidebarPane(
    "My Sidebar",
    function (sidebar) {
      // sidebar initialization code here
      sidebar.setObject({ some_data: "Some data to show" });
    }
  );
   