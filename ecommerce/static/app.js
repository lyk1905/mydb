(function () {
  var key = "nanxiang-basket";
  var basket = document.querySelector("[data-basket]");
  var list = document.querySelector("[data-basket-list]");
  var empty = document.querySelector("[data-basket-empty]");
  var total = document.querySelector("[data-basket-total]");
  var count = document.querySelector("[data-basket-count]");

  function load() {
    try {
      var parsed = JSON.parse(localStorage.getItem(key) || "[]");
      return Array.isArray(parsed) ? parsed.filter(validItem) : [];
    } catch (error) {
      return [];
    }
  }

  function validItem(item) {
    return item && typeof item.id === "string" && typeof item.name === "string" && Number.isInteger(item.price) && Number.isInteger(item.qty) && item.qty > 0 && item.qty < 100;
  }

  function save(items) {
    localStorage.setItem(key, JSON.stringify(items));
    render(items);
  }

  function money(cents) {
    return "¥" + Math.floor(cents / 100) + "." + String(cents % 100).padStart(2, "0");
  }

  function render(items) {
    var sum = 0;
    var pieces = 0;
    list.replaceChildren();
    items.forEach(function (item) {
      sum += item.price * item.qty;
      pieces += item.qty;
      var row = document.createElement("li");
      row.className = "basket-row";
      var name = document.createElement("span");
      name.textContent = item.name + " × " + item.qty;
      var price = document.createElement("span");
      price.textContent = money(item.price * item.qty);
      var remove = document.createElement("button");
      remove.type = "button";
      remove.textContent = "移出";
      remove.addEventListener("click", function () {
        save(load().filter(function (entry) { return entry.id !== item.id; }));
      });
      row.append(name, price, remove);
      list.append(row);
    });
    empty.hidden = items.length > 0;
    total.textContent = money(sum);
    count.textContent = String(pieces);
  }

  document.addEventListener("click", function (event) {
    var add = event.target.closest("[data-add]");
    if (add && !add.disabled) {
      var items = load();
      var id = add.getAttribute("data-id");
      var found = items.find(function (item) { return item.id === id; });
      if (found) {
        found.qty += 1;
      } else {
        items.push({ id: id, name: add.getAttribute("data-name"), price: Number(add.getAttribute("data-price")), qty: 1 });
      }
      save(items);
      basket.hidden = false;
      return;
    }
    if (event.target.closest("[data-open-basket]")) basket.hidden = false;
    if (event.target.closest("[data-close-basket]") || event.target === basket) basket.hidden = true;
  });

  render(load());
})();
