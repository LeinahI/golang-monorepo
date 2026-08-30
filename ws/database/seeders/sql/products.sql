INSERT INTO products (category_id, name, slug, description, price)
SELECT c.id, p.name, p.slug, p.description, p.price
FROM (
    VALUES
        ('electronics', 'Wireless Mouse', 'wireless-mouse', 'Ergonomic wireless mouse', 29.99),
        ('electronics', 'Mechanical Keyboard', 'mechanical-keyboard', 'RGB mechanical keyboard', 89.99),
        ('books', 'Go in Action', 'go-in-action', 'Practical Go programming book', 39.99)
) AS p(category_slug, name, slug, description, price)
JOIN product_categories c ON c.slug = p.category_slug
ON CONFLICT (slug) DO NOTHING;