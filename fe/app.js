fetch("http://localhost:8080/")
    .then(response => {
        if (!response.ok) {
            throw new Error("HTTP error " + response.status);
        }
        return response.json();
    })
    .then(data => {
        const tbody = document.querySelector("#env-table tbody");
        tbody.innerHTML = ""; // clear table

        Object.entries(data).forEach(([key, value]) => {
            const row = document.createElement("tr");

            const keyCell = document.createElement("td");
            keyCell.textContent = key;

            const valueCell = document.createElement("td");
            valueCell.textContent = value;

            row.appendChild(keyCell);
            row.appendChild(valueCell);
            tbody.appendChild(row);
        });
    })
    .catch(err => {
        const errorBox = document.getElementById("error");
        errorBox.textContent = "Failed to load environment variables: " + err.message;
        errorBox.classList.remove("hidden");
    });
