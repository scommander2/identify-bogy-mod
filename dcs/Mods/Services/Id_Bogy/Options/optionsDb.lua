local DbOption = require("Options.DbOption")

return {
    forwardEnabled = DbOption.new():setValue(true):checkbox(),
    clientHost = DbOption.new():setValue("127.0.0.1"):editbox(),
    clientPort = DbOption.new():setValue("13303"):editbox(),
}
