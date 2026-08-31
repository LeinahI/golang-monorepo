INSERT INTO products (category_id, name, slug, description, price, stock)
SELECT c.id, p.name, p.slug, p.description, p.price, p.stock
FROM (
    VALUES
        ('electronics', 'Wireless Mouse', 'wireless-mouse', 'Ergonomic wireless mouse', 29.99, 50),
        ('electronics', 'Mechanical Keyboard', 'mechanical-keyboard', 'RGB mechanical keyboard', 89.99, 25),
        ('books', 'Go in Action', 'go-in-action', 'Practical Go programming book', 39.99, 100)
) AS p(category_slug, name, slug, description, price, stock)
JOIN product_categories c ON c.slug = p.category_slug
ON CONFLICT (slug) DO NOTHING;