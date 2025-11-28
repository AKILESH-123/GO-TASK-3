package main
import "fmt"
type Contact struct {
    Name  string
    Phone string
    Email string
}
func main() {
    addressBook := []Contact{} 
    var choice int
    for {
        fmt.Println("\n--- Address Book Menu ---")
        fmt.Println("1. Add Contact")
        fmt.Println("2. View All Contacts")
        fmt.Println("3. Search Contact")
        fmt.Println("4. Delete Contact")
        fmt.Println("5. Exit")
        fmt.Print("Enter your choice: ")
        fmt.Scan(&choice)

        switch choice {
        case 1:
            addressBook = addContact(addressBook)
        case 2:
            viewContacts(addressBook)
        case 3:
            searchContact(addressBook)
        case 4:
            addressBook = deleteContact(addressBook)
        case 5:
            fmt.Println("Exiting...")
            return
        default:
            fmt.Println("Invalid choice, try again!")
        }
    }
}
func addContact(book []Contact) []Contact {
    var name, phone, email string

    fmt.Print("Enter Name: ")
    fmt.Scan(&name)

    fmt.Print("Enter Phone: ")
    fmt.Scan(&phone)

    fmt.Print("Enter Email: ")
    fmt.Scan(&email)

    newContact := Contact{Name: name, Phone: phone, Email: email}
    book = append(book, newContact)

    fmt.Println("Contact added successfully!")
    return book
}
func viewContacts(book []Contact) {
    fmt.Println("\n--- All Contacts ---")
    for i, c := range book {
        fmt.Printf("%d. %s | %s | %s\n", i+1, c.Name, c.Phone, c.Email)
    }
}
func searchContact(book []Contact) {
    var name string
    fmt.Print("Enter name to search: ")
    fmt.Scan(&name)

    for _, c := range book {
        if c.Name == name {
            fmt.Println("\nContact Found:")
            fmt.Println("Name :", c.Name)
            fmt.Println("Phone:", c.Phone)
            fmt.Println("Email:", c.Email)
            return
        }
    }
    fmt.Println("Contact not found!")
}
func deleteContact(book []Contact) []Contact {
    var name string
    fmt.Print("Enter name to delete: ")
    fmt.Scan(&name)

    for i, c := range book {
        if c.Name == name {
            book = append(book[:i], book[i+1:]...) 
            fmt.Println("Contact deleted!")
            return book
        }
    }
    fmt.Println("Contact not found!")
    return book
}
